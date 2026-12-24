package vps

import (
	"context"
	"xiaoheiplay/internal/app/ports"
	"xiaoheiplay/internal/domain"
)

// Only an explicit administrator deletion carries a refund instruction.
// Expiry cleanup and customer refunds must never trigger an additional credit.
type AdminDeleteRefunder interface {
	RefundDeleted(context.Context, int64, domain.VPSInstance, string) error
}
type AdminDeletion struct {
	AdminID int64  `json:"admin_id"`
	Reason  string `json:"reason"`
}

func (s *Service) SetAdminDeleteRefunder(r AdminDeleteRefunder) { s.refunder = r }

func finishDeletion(ctx context.Context, repo ports.VPSRepository, i domain.VPSInstance, admin *AdminDeletion, r AdminDeleteRefunder) error {
	// Only the worker which removes this exact binding can issue a refund.
	if guard, ok := repo.(interface {
		DeleteBoundInstance(context.Context, domain.VPSInstance) error
	}); ok {
		if err := guard.DeleteBoundInstance(ctx, i); err != nil {
			return err
		}
	} else if err := repo.DeleteInstance(ctx, i.ID); err != nil {
		return err
	}
	if admin != nil && (r == nil || r.RefundDeleted(ctx, admin.AdminID, i, admin.Reason) != nil) {
		return domain.ErrDeleteRefund
	}
	return nil
}

func SubmitDelete(ctx context.Context, repo ports.VPSRepository, cli AutomationClient, i domain.VPSInstance, admin *AdminDeletion, r AdminDeleteRefunder, submit func(context.Context) error) (bool, error) {
	var target string
	if admin != nil {
		target = mustJSON(admin)
	}
	return submitOperation(ctx, repo, cli, i, "delete", target, submit, func(save context.Context, done bool) error {
		if !done {
			return nil
		}
		return finishDeletion(save, repo, i, admin, r)
	})
}
