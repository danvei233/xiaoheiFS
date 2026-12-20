package ports

import (
	"context"
	"xiaoheiplay/internal/domain"
)

type AutomationTaskRepository interface {
	BeginOperation(context.Context, *domain.InstanceOperation) error
	SaveOperation(context.Context, domain.InstanceOperation) error
	DueOperations(context.Context, int) ([]domain.InstanceOperation, error)
	ListAutomationTasks(context.Context, domain.TaskFilter) ([]domain.AutomationTask, int, error)
	RecheckAutomationTask(context.Context, string, int64) error
}
