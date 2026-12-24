package ports

import (
	"context"
	"xiaoheiplay/internal/domain"
)

// ChannelPayments is the persistent checkout boundary. Updates must compare
// the previous state in the database, not just in a worker's memory.
type ChannelPayments interface {
	ReserveCheckout(context.Context, *domain.PaymentAttempt) error
	CurrentCheckout(context.Context, string, int64) (domain.PaymentAttempt, error)
	FindCheckout(context.Context, string, string, string) (domain.PaymentAttempt, error)
	SaveCheckout(context.Context, domain.PaymentAttempt) error
	CloseCheckout(context.Context, int64) error
	ClaimReceipt(context.Context, domain.PaymentAttempt, string) error
	FinishReceipt(context.Context, int64, string) error
	DueCheckouts(context.Context, int64, int) ([]domain.PaymentAttempt, error)
	ScheduleCheck(context.Context, int64, int64, int64) (bool, error)
	RecordPaymentException(context.Context, domain.PaymentException) error
	ListPaymentExceptions(context.Context, int, int) ([]domain.PaymentException, error)
	PaymentException(context.Context, int64) (domain.PaymentException, error)
	SetReversalState(context.Context, int64, string, string, string, int64) error
}
type RechargeApprover interface {
	Approve(context.Context, int64, int64) (domain.WalletOrder, *domain.Wallet, error)
}
