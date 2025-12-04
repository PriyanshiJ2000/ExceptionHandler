package service

import (
	"context"
	"fmt"
	"log"
	"notificationService/domain"
	"notificationService/repository"
	"notificationService/strategy"
	"sync"
	"time"

	"github.com/google/uuid"
)

type NotificationService interface {
	Send(ctx context.Context, req *domain.NotificationRequest) (string, error)
	SendBulk(ctx context.Context, reqs []*domain.NotificationRequest) ([]string, error)
	GetDeliveryStatus(ctx context.Context, notificationID string) (domain.NotificationDeliveryStatus, error)
	Start(ctx context.Context)
	Stop(ctx context.Context)
}

type notificationService struct {
	config                   *domain.NotificationConfig
	repository               repository.NotificationRepository
	userPreferenceRepository repository.UserPreferenceRepository
	strategies               map[domain.ChannelType]strategy.NotificationStrategy
	scheduler                SchedulerService
	workerPool               WorkerPoolService
	retry                    RetryService
	ctx                      context.Context
	cancel                   context.CancelFunc
	wg                       sync.WaitGroup
}

func NewNotificationService(
	config *domain.NotificationConfig,
	repo repository.NotificationRepository,
	userPrefRepo repository.UserPreferenceRepository,
	strategies map[domain.ChannelType]strategy.NotificationStrategy,
) NotificationService {
	svc := &notificationService{
		config:                   config,
		repository:               repo,
		userPreferenceRepository: userPrefRepo,
		strategies:               strategies,
	}
	return svc
}

// Start initializes and starts all background services
func (s *notificationService) Start(ctx context.Context) {
	s.ctx, s.cancel = context.WithCancel(ctx)

	// Initialize worker pool
	s.workerPool = NewWorkerPoolService(s.config)
	s.workerPool.Start(s.ctx, s.processJob)

	// Initialize retry service (cast to interface)
	retryService := NewRetryService(s.config.RetryConfig, s.onRetryReady, 10*time.Second)
	s.retry = retryService

	// Initialize scheduler for scheduled notifications
	s.scheduler = NewSchedulerService(s.onScheduledReady, s.config.BatchInterval)
	go s.scheduler.Start(s.ctx)

	log.Printf("🚀 Notification service started (workers=%d)\n", s.config.WorkerPoolSize)
}

// Stop gracefully shuts down all services
func (s *notificationService) Stop(ctx context.Context) {
	log.Println("🛑 Stopping notification service...")

	if s.scheduler != nil {
		s.scheduler.Stop(ctx)
	}
	if s.retry != nil {
		s.retry.Stop(ctx)
	}
	if s.workerPool != nil {
		s.workerPool.Stop(ctx)
	}
	if s.cancel != nil {
		s.cancel()
	}

	log.Println("✅ Notification service stopped")
}

// Send creates and dispatches a notification to all specified channels
func (s *notificationService) Send(ctx context.Context, req *domain.NotificationRequest) (string, error) {
	// 1. Validate request
	if err := s.validateRequest(req); err != nil {
		return "", err
	}

	// 2. Check user preferences
	if err := s.checkUserPreferences(ctx, req.UserID); err != nil {
		return "", err
	}

	// 3. Apply default priority from config if not set
	priority := req.Priority
	if priority == 0 {
		priority = s.config.DefaultPriority
	}

	// 4. Build notification
	notificationID := uuid.New().String()
	var scheduledAt *time.Time
	if !req.ScheduledAt.IsZero() {
		scheduledAt = &req.ScheduledAt
	}

	// Store channels in metadata for scheduled notifications
	metadata := req.Data
	if metadata == nil {
		metadata = make(map[string]interface{})
	}
	metadata["_channels"] = req.Channel

	notification := &domain.Notification{
		ID:          notificationID,
		UserID:      req.UserID,
		Priority:    priority,
		ScheduledAt: scheduledAt,
		Subject:     req.Subject,
		Body:        req.Body,
		Message:     req.Body, // Use Body for SMS if Message not specified
		Metadata:    metadata,
		CreatedAt:   time.Now(),
	}

	// 5. Save notification to repository
	if err := s.repository.Save(ctx, notification); err != nil {
		return "", err
	}

	// 6. Handle scheduled vs immediate
	if notification.IsScheduled() {
		s.scheduler.Schedule(ctx, notification)
		log.Printf("📅 Notification %s scheduled for %s\n", notificationID, notification.ScheduledAt.Format(time.RFC3339))
		return notificationID, nil
	}

	// 7. Dispatch to all channels immediately
	s.dispatchToChannels(ctx, notification, req.Channel)

	return notificationID, nil
}

// validateRequest validates the notification request
func (s *notificationService) validateRequest(req *domain.NotificationRequest) error {
	if req.UserID == "" {
		return domain.ErrInvalidConfig
	}
	if len(req.Channel) == 0 {
		return domain.ErrInvalidChannel
	}
	return nil
}

// checkUserPreferences validates user hasn't opted out
func (s *notificationService) checkUserPreferences(ctx context.Context, userID string) error {
	pref, err := s.userPreferenceRepository.Get(ctx, userID)
	if err != nil && err != domain.ErrUserPreferenceNotFound {
		return err
	}
	if pref != nil && pref.OptOut {
		return domain.ErrUserOptedOut
	}
	return nil
}

// isChannelDisabledForUser checks if a specific channel is disabled for user
func (s *notificationService) isChannelDisabledForUser(ctx context.Context, userID string, channel domain.ChannelType) bool {
	pref, err := s.userPreferenceRepository.Get(ctx, userID)
	if err != nil {
		return false
	}
	if channelPref, ok := pref.ChannelSettings[channel]; ok {
		return !channelPref.Enabled
	}
	return false
}

// dispatchToChannels creates jobs for each channel and enqueues them
func (s *notificationService) dispatchToChannels(ctx context.Context, notification *domain.Notification, channels []domain.ChannelType) {
	for _, channel := range channels {
		// Check if channel is disabled for user
		if s.isChannelDisabledForUser(ctx, notification.UserID, channel) {
			log.Printf("⏭️ Skipping channel %s for user %s (disabled)\n", channel, notification.UserID)
			continue
		}

		// Check if strategy exists for channel
		if _, ok := s.strategies[channel]; !ok {
			log.Printf("⚠️ No strategy registered for channel %s\n", channel)
			continue
		}

		// Get max retries from channel config or default
		maxRetries := s.config.RetryConfig.MaxRetries
		if channelConfig, ok := s.config.Channels[channel]; ok && channelConfig.RetryConfig != nil {
			maxRetries = channelConfig.RetryConfig.MaxRetries
		}

		// Create delivery log
		deliveryLog := &domain.NotificationDeliveryLog{
			ID:              uuid.New().String(),
			NotificationID:  notification.ID,
			ChannelType:     channel,
			Attempt:         0,
			MaxRetries:      maxRetries,
			Status:          domain.NotificationDeliveryStatusPending,
			LastAttemptedAt: time.Now(),
		}

		// Save delivery log to repository
		if err := s.repository.SaveDeliveryLog(ctx, deliveryLog); err != nil {
			log.Printf("✗ Failed to save delivery log for channel %s: %s\n", channel, err.Error())
			continue
		}

		// Create job
		job := &Job{
			Notification: notification,
			DeliveryLog:  deliveryLog,
			Channel:      channel,
		}

		// Enqueue job
		if err := s.workerPool.Enqueue(ctx, job); err != nil {
			log.Printf("✗ Failed to enqueue job for channel %s: %s\n", channel, err.Error())
			deliveryLog.MarkAsFailed()
			deliveryLog.Error = err.Error()
			s.repository.UpdateDeliveryStatus(ctx, notification.ID, channel, domain.NotificationDeliveryStatusFailed)
			continue
		}

		log.Printf("📤 Queued notification %s for channel %s\n", notification.ID, channel)
	}
}

// processJob is called by workers to process each job
func (s *notificationService) processJob(ctx context.Context, job *Job) error {
	notification := job.Notification
	deliveryLog := job.DeliveryLog
	channel := job.Channel

	// Update attempt info
	deliveryLog.Attempt++
	deliveryLog.LastAttemptedAt = time.Now()
	deliveryLog.MarkAsAttempted()

	// Get strategy for this channel
	strat, ok := s.strategies[channel]
	if !ok {
		err := fmt.Errorf("no strategy for channel %s", channel)
		s.handleDeliveryFailure(ctx, job, err)
		return err
	}

	// Attempt to send
	if err := strat.Send(ctx, notification); err != nil {
		s.handleDeliveryFailure(ctx, job, err)
		return err
	}

	// Success!
	deliveryLog.MarkAsSent()
	s.repository.UpdateDeliveryStatus(ctx, notification.ID, channel, domain.NotificationDeliveryStatusSent)

	log.Printf("✓ Delivered notification %s via %s (attempt %d)\n",
		notification.ID, channel, deliveryLog.Attempt)

	return nil
}

// handleDeliveryFailure handles failed delivery and schedules retry if needed
func (s *notificationService) handleDeliveryFailure(ctx context.Context, job *Job, err error) {
	deliveryLog := job.DeliveryLog
	notification := job.Notification

	log.Printf("✗ Failed notification %s via %s: %s (attempt %d/%d)\n",
		notification.ID, job.Channel, err.Error(),
		deliveryLog.Attempt, deliveryLog.MaxRetries)

	deliveryLog.Error = err.Error()

	// Check if we should retry
	if deliveryLog.ShouldRetry() {
		s.retry.ScheduleRetry(ctx, job)
		nextRetryAt := time.Now().Add(s.retry.CalculateBackoffDelay(ctx, job))
		deliveryLog.MarkAsRetrying(nextRetryAt)
		log.Printf("↻ Retry scheduled for notification %s at %s\n",
			notification.ID, nextRetryAt.Format(time.RFC3339))
	} else {
		deliveryLog.MarkAsFailed()
		s.repository.UpdateDeliveryStatus(ctx, notification.ID, job.Channel, domain.NotificationDeliveryStatusFailed)
		log.Printf("✗ Notification %s via %s failed permanently after %d attempts\n",
			notification.ID, job.Channel, deliveryLog.Attempt)
	}
}

// onRetryReady is called when a retry job is ready to be reprocessed
func (s *notificationService) onRetryReady(ctx context.Context, job *Job) error {
	log.Printf("↻ Retrying notification %s via %s\n", job.Notification.ID, job.Channel)
	return s.workerPool.Enqueue(ctx, job)
}

// GetDeliveryStatus returns the delivery status of a notification (exported - matches interface)
func (s *notificationService) GetDeliveryStatus(ctx context.Context, notificationID string) (domain.NotificationDeliveryStatus, error) {
	deliveryLog, err := s.repository.GetDeliveryLog(ctx, notificationID)
	if err != nil {
		return "", err
	}
	return deliveryLog.Status, nil
}

// onScheduledReady is called when a scheduled notification is ready to be sent
func (s *notificationService) onScheduledReady(ctx context.Context, notification *domain.Notification) error {
	log.Printf("⏰ Scheduled notification %s is now ready\n", notification.ID)

	// Extract channels from metadata
	var channels []domain.ChannelType
	if notification.Metadata != nil {
		if channelData, ok := notification.Metadata["_channels"]; ok {
			if channelList, ok := channelData.([]domain.ChannelType); ok {
				channels = channelList
			}
		}
	}

	// If no channels found in metadata, use all registered strategies
	if len(channels) == 0 {
		for channelType := range s.strategies {
			channels = append(channels, channelType)
		}
	}

	// Dispatch to all channels
	s.dispatchToChannels(ctx, notification, channels)
	return nil
}

// SendBulk sends notifications to multiple requests
func (s *notificationService) SendBulk(ctx context.Context, reqs []*domain.NotificationRequest) ([]string, error) {
	var (
		ids []string
		mu  sync.Mutex
		wg  sync.WaitGroup
	)

	// Use batch size from config
	batchSize := s.config.BatchSize
	if batchSize <= 0 {
		batchSize = 100
	}

	// Process in batches
	for i := 0; i < len(reqs); i += batchSize {
		end := i + batchSize
		if end > len(reqs) {
			end = len(reqs)
		}
		batch := reqs[i:end]

		for _, req := range batch {
			wg.Add(1)
			go func(r *domain.NotificationRequest) {
				defer wg.Done()
				id, err := s.Send(ctx, r)
				if err == nil {
					mu.Lock()
					ids = append(ids, id)
					mu.Unlock()
				} else {
					log.Printf("⚠️ Failed to send to user %s: %s\n", r.UserID, err.Error())
				}
			}(req)
		}
		wg.Wait()
	}

	return ids, nil
}
