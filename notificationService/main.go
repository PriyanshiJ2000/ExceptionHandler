package main

import (
	"context"
	"fmt"
	"log"
	"notificationService/domain"
	"notificationService/repository"
	"notificationService/service"
	"notificationService/strategy"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
)

func main() {
	ctx := context.Background()

	// 1. Initialize configuration
	config := createConfig()

	// 2. Initialize repositories
	notificationRepo := repository.NewNotificationRepository()
	userPrefRepo := repository.NewUserPreferenceRepository()

	// 3. Initialize channel strategies
	strategies := createStrategies(config)

	// 4. Create notification service
	notificationSvc := service.NewNotificationService(
		config,
		notificationRepo,
		userPrefRepo,
		strategies,
	)

	// 5. Start the service
	notificationSvc.Start(ctx)

	// 6. Setup graceful shutdown
	shutdownChan := make(chan os.Signal, 1)
	signal.Notify(shutdownChan, os.Interrupt, syscall.SIGTERM)

	// 7. Run demo notifications
	go runDemo(ctx, notificationSvc, userPrefRepo)

	// 8. Wait for shutdown signal
	<-shutdownChan
	fmt.Println("\n📛 Received shutdown signal")

	// 9. Graceful shutdown
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	notificationSvc.Stop(shutdownCtx)
}

func createConfig() *domain.NotificationConfig {
	return &domain.NotificationConfig{
		WorkerPoolSize:  5,
		DefaultPriority: domain.PriorityMedium,
		BatchSize:       50,
		BatchInterval:   10 * time.Second,
		QueueSize: map[domain.Priority]int{
			domain.PriorityHigh:   100,
			domain.PriorityMedium: 200,
			domain.PriorityLow:    300,
		},
		RetryConfig: &domain.RetryConfig{
			MaxRetries:    3,
			BaseDelay:     5 * time.Second,
			MaxDelay:      1 * time.Minute,
			BackoffFactor: 2.0,
		},
		Channels: map[domain.ChannelType]*domain.ChannelConfig{
			domain.ChannelTypeEmail: {
				ChannelType:      domain.ChannelTypeEmail,
				Enabled:          true,
				RateLimitPerUser: 100,
				RateLimitWindow:  time.Hour,
			},
			domain.ChannelTypeSMS: {
				ChannelType:      domain.ChannelTypeSMS,
				Enabled:          true,
				RateLimitPerUser: 10,
				RateLimitWindow:  time.Hour,
			},
		},
	}
}

func createStrategies(config *domain.NotificationConfig) map[domain.ChannelType]strategy.NotificationStrategy {
	return map[domain.ChannelType]strategy.NotificationStrategy{
		domain.ChannelTypeEmail: strategy.NewEmailStrategy(config),
		domain.ChannelTypeSMS:   strategy.NewSMSStrategy(config),
	}
}

func runDemo(ctx context.Context, svc service.NotificationService, userPrefRepo repository.UserPreferenceRepository) {
	// Wait for service to start
	time.Sleep(1 * time.Second)

	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Println("📧 NOTIFICATION SERVICE DEMO")
	fmt.Println(strings.Repeat("=", 60))

	// Demo 1: Single channel notification
	fmt.Println("\n🔹 Demo 1: Single Channel (Email)")
	id1, err := svc.Send(ctx, &domain.NotificationRequest{
		UserID:   "user@example.com",
		Channel:  []domain.ChannelType{domain.ChannelTypeEmail},
		Priority: domain.PriorityHigh,
		Subject:  "Welcome to Our Platform!",
		Body:     "Thank you for signing up. We're excited to have you!",
	})
	if err != nil {
		log.Printf("Error: %s\n", err)
	} else {
		fmt.Printf("   Created notification: %s\n", id1)
	}

	time.Sleep(500 * time.Millisecond)

	// Demo 2: Multi-channel notification
	fmt.Println("\n🔹 Demo 2: Multi-Channel (Email + SMS)")
	id2, err := svc.Send(ctx, &domain.NotificationRequest{
		UserID: "user@example.com",
		Channel: []domain.ChannelType{
			domain.ChannelTypeEmail,
			domain.ChannelTypeSMS,
		},
		Priority: domain.PriorityHigh,
		Subject:  "Order Confirmed",
		Body:     "Your order #12345 has been confirmed and will be shipped soon.",
	})
	if err != nil {
		log.Printf("Error: %s\n", err)
	} else {
		fmt.Printf("   Created notification: %s\n", id2)
	}

	time.Sleep(500 * time.Millisecond)

	// Demo 3: Scheduled notification
	fmt.Println("\n🔹 Demo 3: Scheduled Notification (in 15 seconds)")
	scheduledTime := time.Now().Add(15 * time.Second)
	id3, err := svc.Send(ctx, &domain.NotificationRequest{
		UserID:      "user@example.com",
		Channel:     []domain.ChannelType{domain.ChannelTypeEmail},
		Priority:    domain.PriorityMedium,
		Subject:     "Reminder: Complete Your Profile",
		Body:        "Don't forget to complete your profile to unlock all features!",
		ScheduledAt: scheduledTime,
	})
	if err != nil {
		log.Printf("Error: %s\n", err)
	} else {
		fmt.Printf("   Scheduled notification: %s (at %s)\n", id3, scheduledTime.Format(time.RFC3339))
	}

	time.Sleep(500 * time.Millisecond)

	// Demo 4: Different priority levels
	fmt.Println("\n🔹 Demo 4: Different Priority Levels")
	priorities := []struct {
		priority domain.Priority
		name     string
	}{
		{domain.PriorityHigh, "HIGH"},
		{domain.PriorityMedium, "MEDIUM"},
		{domain.PriorityLow, "LOW"},
	}

	for _, p := range priorities {
		_, err := svc.Send(ctx, &domain.NotificationRequest{
			UserID:   fmt.Sprintf("user_%s@example.com", p.name),
			Channel:  []domain.ChannelType{domain.ChannelTypeEmail},
			Priority: p.priority,
			Subject:  fmt.Sprintf("%s Priority Message", p.name),
			Body:     fmt.Sprintf("This is a %s priority notification.", p.name),
		})
		if err != nil {
			log.Printf("Error sending %s priority: %s\n", p.name, err)
		} else {
			fmt.Printf("   Sent %s priority notification\n", p.name)
		}
	}

	time.Sleep(500 * time.Millisecond)

	// Demo 5: User with preference (opt-out)
	fmt.Println("\n🔹 Demo 5: User Preferences (Opt-out)")

	// Save a user preference with opt-out
	userPrefRepo.Save(ctx, &domain.UserPreference{
		UserID: "optout@example.com",
		OptOut: true,
	})

	_, err = svc.Send(ctx, &domain.NotificationRequest{
		UserID:   "optout@example.com",
		Channel:  []domain.ChannelType{domain.ChannelTypeEmail},
		Priority: domain.PriorityHigh,
		Subject:  "This should be blocked",
		Body:     "User has opted out",
	})
	if err != nil {
		fmt.Printf("   Expected error: %s ✓\n", err)
	}

	// Demo 6: User with channel-specific preference
	fmt.Println("\n🔹 Demo 6: Channel-Specific Preferences")

	// Save a user preference with SMS disabled
	userPrefRepo.Save(ctx, &domain.UserPreference{
		UserID: "nosms@example.com",
		OptOut: false,
		ChannelSettings: map[domain.ChannelType]domain.ChannelPreference{
			domain.ChannelTypeSMS: {Enabled: false},
		},
	})

	id6, err := svc.Send(ctx, &domain.NotificationRequest{
		UserID: "nosms@example.com",
		Channel: []domain.ChannelType{
			domain.ChannelTypeEmail,
			domain.ChannelTypeSMS,
		},
		Priority: domain.PriorityMedium,
		Subject:  "Mixed Channels",
		Body:     "Email should send, SMS should skip",
	})
	if err != nil {
		log.Printf("Error: %s\n", err)
	} else {
		fmt.Printf("   Created notification: %s (SMS skipped)\n", id6)
	}

	time.Sleep(500 * time.Millisecond)

	// Demo 7: Bulk send
	fmt.Println("\n🔹 Demo 7: Bulk Send to Multiple Users")

	var bulkReqs []*domain.NotificationRequest
	for i := 1; i <= 5; i++ {
		bulkReqs = append(bulkReqs, &domain.NotificationRequest{
			UserID:   fmt.Sprintf("bulk_user_%d@example.com", i),
			Channel:  []domain.ChannelType{domain.ChannelTypeEmail},
			Priority: domain.PriorityLow,
			Subject:  "Bulk Announcement",
			Body:     "This is a bulk notification sent to multiple users.",
		})
	}

	ids, err := svc.SendBulk(ctx, bulkReqs)
	if err != nil {
		log.Printf("Bulk send error: %s\n", err)
	} else {
		fmt.Printf("   Sent %d bulk notifications\n", len(ids))
	}

	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Println("✅ Demo completed! Waiting for scheduled notification...")
	fmt.Println("   Press Ctrl+C to exit")
	fmt.Println(strings.Repeat("=", 60))

	// Wait for scheduled notification to trigger
	time.Sleep(20 * time.Second)
}
