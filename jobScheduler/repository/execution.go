package repository

import "jobScheduler/domain"

type ExecutionRepository interface {
	// Define methods for execution repository here
	Create(execution *domain.Execution) error
	GetByID(id string) (*domain.Execution, error)
	GetByJobID(jobID string) ([]*domain.Execution, error)
	GetLatestByJobID(jobID string) (*domain.Execution, error)
	Update(execution *domain.Execution) error
}

type executionRepository struct {
	executions        map[string]*domain.Execution
	executionsByJobID map[string][]string
}

func NewExecutionRepository() ExecutionRepository {
	return &executionRepository{
		executions:        make(map[string]*domain.Execution),
		executionsByJobID: make(map[string][]string),
	}
}

// Implement repository methods here
func (r *executionRepository) Create(execution *domain.Execution) error {
	r.executions[execution.JobID] = execution
	r.executionsByJobID[execution.JobID] = append(r.executionsByJobID[execution.JobID], execution.JobID)
	return nil
}

func (r *executionRepository) GetByID(id string) (*domain.Execution, error) {
	execution, exists := r.executions[id]
	if !exists {
		return nil, nil
	}
	return execution, nil
}

func (r *executionRepository) GetByJobID(jobID string) ([]*domain.Execution, error) {
	var executions []*domain.Execution
	ids, exists := r.executionsByJobID[jobID]
	if !exists {
		return executions, nil
	}
	for _, id := range ids {
		executions = append(executions, r.executions[id])
	}
	return executions, nil
}

func (r *executionRepository) GetLatestByJobID(jobID string) (*domain.Execution, error) {
	ids, exists := r.executionsByJobID[jobID]
	if !exists || len(ids) == 0 {
		return nil, nil
	}
	latestID := ids[len(ids)-1]
	return r.executions[latestID], nil
}

func (r *executionRepository) Update(execution *domain.Execution) error {
	r.executions[execution.JobID] = execution
	return nil
}
