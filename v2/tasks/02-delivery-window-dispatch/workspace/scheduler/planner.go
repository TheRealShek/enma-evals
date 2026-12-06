package scheduler

import (
	"time"

	"evaltask/dispatcher"
	"evaltask/domain"
)

// Job represents an internal scheduled delivery task.
type Job struct {
	OrderID     string
	Destination string
	Priority    string
	WindowStart *time.Time
	WindowEnd   *time.Time
}

// Planner validates scheduling jobs and forwards them to the dispatcher.
type Planner struct {
	dispatch *dispatcher.Service
}

// NewPlanner constructs a Planner backed by the given dispatcher Service.
func NewPlanner(dispatch *dispatcher.Service) *Planner {
	return &Planner{dispatch: dispatch}
}

// ScheduleJob validates priority and optional window bounds before dispatching.
func (p *Planner) ScheduleJob(job Job) (dispatcher.DispatchRecord, error) {
	prio, err := domain.NormalizePriority(job.Priority)
	if err != nil {
		return dispatcher.DispatchRecord{}, err
	}

	window, err := domain.OptionalWindow(job.WindowStart, job.WindowEnd)
	if err != nil {
		return dispatcher.DispatchRecord{}, err
	}

	return p.dispatch.Dispatch(dispatcher.DispatchRequest{
		OrderID:     job.OrderID,
		Destination: job.Destination,
		Priority:    prio,
		Window:      window,
	})
}
