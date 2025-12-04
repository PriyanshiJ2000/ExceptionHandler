package repository

import (
	"jobScheduler/domain"
	"time"
)

type JobRepository interface {
	// Define methods for job repository here
	Create(job *domain.Job) error
	GetJobsReadyForExecution(from time.Time) ([]*domain.Job, error)
	GetByID(id string) (*domain.Job, error)
	Update(job *domain.Job) error
	UpdateStatus(id string, status domain.JobStatus) error
	RemoveJob(id string) error
}

type jobRepository struct {
	jobsByID     map[string]*domain.Job
	jobsByTime   []*domain.Job
	jobsByStatus map[domain.JobStatus][]*domain.Job
}

func NewJobRepository() JobRepository {
	return &jobRepository{
		jobsByID:     make(map[string]*domain.Job),
		jobsByTime:   []*domain.Job{},
		jobsByStatus: make(map[domain.JobStatus][]*domain.Job),
	}
}

// Implement repository methods here
func (r *jobRepository) Create(job *domain.Job) error {
	//validate the job should happen in the service
	job.Status = domain.JobStatusPending

	r.jobsByID[job.ID] = job
	r.jobsByTime = addInTimeOrder(r.jobsByTime, job)
	r.jobsByStatus[job.Status] = append(r.jobsByStatus[job.Status], job)
	return nil
}

func (r *jobRepository) GetJobsReadyForExecution(from time.Time) ([]*domain.Job, error) {
	var readyJobs []*domain.Job
	for _, job := range r.jobsByTime {
		nextRun := job.Schedule.NextRunTime(from)
		if !nextRun.IsZero() && !nextRun.After(from) && job.Status == domain.JobStatusPending {
			readyJobs = append(readyJobs, job)
		}
	}
	return readyJobs, nil
}

func (r *jobRepository) GetByID(id string) (*domain.Job, error) {
	job, exists := r.jobsByID[id]
	if !exists {
		return nil, nil
	}
	return job, nil
}

func (r *jobRepository) Update(job *domain.Job) error {
	oldJob, exists := r.jobsByID[job.ID]
	if !exists {
		return nil
	}
	r.jobsByID[job.ID] = job
	for i, j := range r.jobsByTime {
		if j.ID == job.ID {
			r.jobsByTime[i] = job
			break
		}
	}

	// Update status mapping
	if oldJob.Status != job.Status {
		// Remove from old status list
		oldStatusJobs := r.jobsByStatus[oldJob.Status]
		for i, j := range oldStatusJobs {
			if j.ID == job.ID {
				r.jobsByStatus[oldJob.Status] = append(oldStatusJobs[:i], oldStatusJobs[i+1:]...)
				break
			}
		}
		// Add to new status list
		r.jobsByStatus[job.Status] = append(r.jobsByStatus[job.Status], job)
	}
	return nil
}

func (r *jobRepository) UpdateStatus(id string, status domain.JobStatus) error {
	job, exists := r.jobsByID[id]
	if !exists {
		return nil
	}
	oldStatus := job.Status
	job.Status = status
	// Update status mapping
	if oldStatus != status {
		// Remove from old status list
		oldStatusJobs := r.jobsByStatus[oldStatus]
		for i, j := range oldStatusJobs {
			if j.ID == job.ID {
				r.jobsByStatus[oldStatus] = append(oldStatusJobs[:i], oldStatusJobs[i+1:]...)
				break
			}
		}
		// Add to new status list
		r.jobsByStatus[status] = append(r.jobsByStatus[status], job)
	}
	return nil
}

func addInTimeOrder(jobs []*domain.Job, newJob *domain.Job) []*domain.Job {
	newTime := newJob.Schedule.NextRunTime(time.Now())
	for i, job := range jobs {
		existingTime := job.Schedule.NextRunTime(time.Now())
		if newTime.Before(existingTime) {
			jobs = append(jobs[:i], append([]*domain.Job{newJob}, jobs[i:]...)...)
			return jobs
		}
	}
	return append(jobs, newJob)
}

func (r *jobRepository) RemoveJob(id string) error {
	job := r.jobsByID[id]
	if job == nil {
		return nil
	}
	delete(r.jobsByID, id)
	for i, job := range r.jobsByTime {
		if job.ID == id {
			r.jobsByTime = append(r.jobsByTime[:i], r.jobsByTime[i+1:]...)
			break
		}
	}
	jobs := r.jobsByStatus[job.Status]
	for i, job := range jobs {
		if job.ID == id {
			jobs = append(jobs[:i], jobs[i+1:]...)
			break
		}
	}
	r.jobsByStatus[job.Status] = jobs

	return nil
}
