package domain

import "time"

// AutomationTask is also the safe projection of provision and resize jobs.
type AutomationTask struct {
	ID             int64     `json:"id"`
	Kind           string    `json:"kind"`
	UserID         int64     `json:"user_id"`
	VPSID          int64     `json:"vps_id"`
	OrderID        int64     `json:"order_id"`
	Action         string    `json:"action"`
	Status         string    `json:"status"`
	RequestID      string    `json:"request_id,omitempty"`
	Controller     string    `json:"controller,omitempty"`
	UpstreamTaskID string    `json:"upstream_task_id,omitempty"`
	LastError      string    `json:"last_error,omitempty"`
	Attempts       int       `json:"attempts"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type InstanceOperation struct {
	AutomationTask
	HostID, GoodsTypeID int64
	TargetJSON          string
	NextCheckAt         *time.Time
}
type TaskFilter struct {
	UserID, VPSID, OrderID int64
	Status, Kind           string
	Offset, Limit          int
}
