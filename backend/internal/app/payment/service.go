package payment

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	appports "xiaoheiplay/internal/app/ports"
	appshared "xiaoheiplay/internal/app/shared"
	"xiaoheiplay/internal/domain"
)

type (
	PaymentProviderInfo  = appshared.PaymentProviderInfo
	PaymentMethodInfo    = appshared.PaymentMethodInfo
	PaymentSelectInput   = appshared.PaymentSelectInput
	PaymentSelectResult  = appshared.PaymentSelectResult
	PaymentCreateRequest = appshared.PaymentCreateRequest
	PaymentCreateResult  = appshared.PaymentCreateResult
	PaymentNotifyResult  = appshared.PaymentNotifyResult
	RawHTTPRequest       = appshared.RawHTTPRequest
)

type Service struct {
	checkout     appports.ChannelPayments
	walletOrders appports.WalletOrderRepository
	recharge     appports.RechargeApprover
	// Bound contention without retaining a lock per historic order. Database
	// constraints arbitrate reservations and receipts across processes.
	locks    [127]sync.Mutex
	orders   appports.OrderRepository
	items    appports.OrderItemRepository
	payments appports.PaymentRepository
	registry appports.PaymentProviderRegistry
	wallets  appports.WalletRepository
	approver appports.OrderApprover
	events   appports.EventPublisher
}

const (
	SceneOrder  = "order"
	SceneWallet = "wallet"
)

type sceneAwareRegistry interface {
	GetProviderSceneEnabled(ctx context.Context, key, scene string) (bool, error)
	UpdateProviderSceneEnabled(ctx context.Context, key, scene string, enabled bool) error
}

func NewService(orders appports.OrderRepository, items appports.OrderItemRepository, payments appports.PaymentRepository, registry appports.PaymentProviderRegistry, wallets appports.WalletRepository, approver appports.OrderApprover, events appports.EventPublisher) *Service {
	checkout, _ := payments.(appports.ChannelPayments)
	walletOrders, _ := wallets.(appports.WalletOrderRepository)
	return &Service{
		checkout: checkout, walletOrders: walletOrders,
		orders:   orders,
		items:    items,
		payments: payments,
		registry: registry,
		wallets:  wallets,
		approver: approver,
		events:   events,
	}
}

func (s *Service) ListProviders(ctx context.Context, includeDisabled bool) ([]PaymentProviderInfo, error) {
	return s.ListProvidersByScene(ctx, includeDisabled, SceneOrder)
}

func normalizeScene(scene string) string {
	scene = strings.ToLower(strings.TrimSpace(scene))
	switch scene {
	case SceneWallet:
		return SceneWallet
	default:
		return SceneOrder
	}
}

func (s *Service) sceneEnabled(ctx context.Context, key, scene string) bool {
	scene = normalizeScene(scene)
	if sr, ok := s.registry.(sceneAwareRegistry); ok {
		enabled, err := sr.GetProviderSceneEnabled(ctx, key, scene)
		if err != nil {
			// Fail closed when scene state cannot be loaded.
			return false
		}
		return enabled
	}
	return true
}

func (s *Service) ListProvidersByScene(ctx context.Context, includeDisabled bool, scene string) ([]PaymentProviderInfo, error) {
	if s.registry == nil {
		return nil, appshared.ErrInvalidInput
	}
	providers, err := s.registry.ListProviders(ctx, includeDisabled)
	if err != nil {
		return nil, err
	}
	out := make([]PaymentProviderInfo, 0, len(providers))
	for _, provider := range providers {
		configJSON, enabled, _ := s.registry.GetProviderConfig(ctx, provider.Key())
		orderEnabled := s.sceneEnabled(ctx, provider.Key(), SceneOrder)
		walletEnabled := s.sceneEnabled(ctx, provider.Key(), SceneWallet)
		sceneEnabled := s.sceneEnabled(ctx, provider.Key(), scene)
		if !includeDisabled && !sceneEnabled {
			continue
		}
		out = append(out, PaymentProviderInfo{
			Key:            provider.Key(),
			Name:           provider.Name(),
			Enabled:        enabled && sceneEnabled,
			ChannelEnabled: enabled,
			OrderEnabled:   orderEnabled,
			WalletEnabled:  walletEnabled,
			SchemaJSON:     provider.SchemaJSON(),
			ConfigJSON:     configJSON,
		})
	}
	return out, nil
}

func (s *Service) UpdateProvider(ctx context.Context, key string, enabled bool, configJSON string) error {
	if s.registry == nil {
		return appshared.ErrInvalidInput
	}
	return s.registry.UpdateProviderConfig(ctx, key, enabled, configJSON)
}

func (s *Service) GetProviderSceneEnabled(ctx context.Context, key, scene string) (bool, error) {
	scene = normalizeScene(scene)
	if s.registry == nil {
		return false, appshared.ErrInvalidInput
	}
	if sr, ok := s.registry.(sceneAwareRegistry); ok {
		return sr.GetProviderSceneEnabled(ctx, key, scene)
	}
	return true, nil
}

func (s *Service) UpdateProviderSceneEnabled(ctx context.Context, key, scene string, enabled bool) error {
	scene = normalizeScene(scene)
	if s.registry == nil {
		return appshared.ErrInvalidInput
	}
	sr, ok := s.registry.(sceneAwareRegistry)
	if !ok {
		return appshared.ErrInvalidInput
	}
	return sr.UpdateProviderSceneEnabled(ctx, key, scene, enabled)
}

func (s *Service) ListUserMethods(ctx context.Context, userID int64) ([]PaymentMethodInfo, error) {
	return s.ListUserMethodsByScene(ctx, userID, SceneOrder)
}

func (s *Service) ListUserMethodsByScene(ctx context.Context, userID int64, scene string) ([]PaymentMethodInfo, error) {
	providers, err := s.ListProvidersByScene(ctx, false, scene)
	if err != nil {
		return nil, err
	}
	var balance int64
	if s.wallets != nil {
		if wallet, err := s.wallets.GetWallet(ctx, userID); err == nil {
			balance = wallet.Balance
		}
	}
	out := make([]PaymentMethodInfo, 0, len(providers))
	for _, provider := range providers {
		if provider.Key == "balance" && normalizeScene(scene) == SceneWallet {
			continue
		}
		info := PaymentMethodInfo{
			Key:        provider.Key,
			Name:       provider.Name,
			SchemaJSON: "{}",
			ConfigJSON: "{}",
		}
		// This is the payer input schema, never the installation credentials.
		if provider.Key == "wechatpay_v3.wechat_jsapi" {
			info.SchemaJSON = provider.SchemaJSON
		}
		if provider.Key != "balance" && provider.Key != "approval" {
			if p, err := s.registry.GetProvider(ctx, provider.Key); err == nil {
				if c, ok := p.(appshared.SettlementProvider); ok {
					info.Capabilities = c.Capabilities()
				}
			}
		}
		if provider.Key == "balance" {
			info.Balance = balance
		}
		out = append(out, info)
	}
	return out, nil
}

func (s *Service) SelectPayment(ctx context.Context, userID int64, orderID int64, input PaymentSelectInput) (PaymentSelectResult, error) {
	return s.SelectPaymentByScene(ctx, SceneOrder, userID, orderID, input)
}

func (s *Service) SelectPaymentByScene(ctx context.Context, scene string, userID int64, orderID int64, input PaymentSelectInput) (PaymentSelectResult, error) {
	if orderID <= 0 || normalizeScene(scene) != SceneOrder {
		return PaymentSelectResult{}, appshared.ErrInvalidInput
	}
	lock := &s.locks[orderID%int64(len(s.locks))]
	lock.Lock()
	defer lock.Unlock()
	if input.Method == "" {
		return PaymentSelectResult{}, appshared.ErrInvalidInput
	}
	if !s.sceneEnabled(ctx, input.Method, scene) {
		return PaymentSelectResult{}, appshared.ErrForbidden
	}
	order, err := s.orders.GetOrder(ctx, orderID)
	if err != nil {
		return PaymentSelectResult{}, err
	}
	if order.UserID != userID {
		return PaymentSelectResult{}, appshared.ErrForbidden
	}
	if order.PurchaseExpired(time.Now()) {
		return PaymentSelectResult{}, domain.ErrOrderExpired
	}
	if order.Status != domain.OrderStatusPendingPayment {
		return PaymentSelectResult{}, appshared.ErrConflict
	}
	if order.TotalAmount <= 0 {
		return PaymentSelectResult{
			Method:  "none",
			Status:  "no_payment_required",
			Paid:    true,
			Message: "no payment required",
		}, nil
	}
	if input.Method == "approval" || input.Method == "balance" {
		if current, ok, err := s.prepare(ctx, SceneOrder, orderID, userID, order.TotalAmount, order.Currency, input.Method); err != nil || ok {
			return current, err
		}
	}
	switch input.Method {
	case "approval":
		return PaymentSelectResult{
			Method:  input.Method,
			Status:  "manual",
			Message: "submit payment proof to /api/v1/orders/{id}/payments",
		}, nil
	case "balance":
		return s.payWithBalance(ctx, order)
	default:
		return s.payWithProvider(ctx, order, input)
	}
}

func (s *Service) HandleNotify(ctx context.Context, key string, req RawHTTPRequest) (PaymentNotifyResult, error) {
	return s.HandleSceneNotify(ctx, SceneOrder, key, req)
}

func (s *Service) payWithBalance(ctx context.Context, order domain.Order) (PaymentSelectResult, error) {
	if s.wallets == nil || s.payments == nil {
		return PaymentSelectResult{}, appshared.ErrInvalidInput
	}
	wallet, err := s.wallets.AdjustWalletBalance(ctx, order.UserID, -order.TotalAmount, "debit", "order", order.ID, "balance payment")
	if err != nil {
		return PaymentSelectResult{}, err
	}
	tradeNo := fmt.Sprintf("BAL-%d-%d", order.ID, time.Now().Unix())
	payment := domain.OrderPayment{
		OrderID:  order.ID,
		UserID:   order.UserID,
		Method:   "balance",
		Amount:   order.TotalAmount,
		Currency: order.Currency,
		TradeNo:  tradeNo,
		Status:   domain.PaymentStatusApproved,
	}
	if err := s.payments.CreatePayment(ctx, &payment); err != nil {
		return PaymentSelectResult{}, err
	}
	if err := s.ensurePendingReview(ctx, order.ID); err != nil && err != appshared.ErrConflict {
		return PaymentSelectResult{}, err
	}
	if s.approver != nil {
		_ = s.approver.ApproveOrder(ctx, 0, order.ID)
	}
	if s.events != nil {
		_, _ = s.events.Publish(ctx, order.ID, "payment.approved", map[string]any{
			"method":   "balance",
			"trade_no": tradeNo,
		})
	}
	return PaymentSelectResult{
		Method:  "balance",
		Status:  string(domain.PaymentStatusApproved),
		TradeNo: tradeNo,
		Paid:    true,
		Balance: wallet.Balance,
	}, nil
}

func (s *Service) payWithProvider(ctx context.Context, order domain.Order, input PaymentSelectInput) (PaymentSelectResult, error) {
	return s.checkoutTarget(ctx, SceneOrder, order.UserID, order.ID, order.TotalAmount, order.Currency, fmt.Sprintf("Order %s", order.OrderNo), input)
}

func (s *Service) ensurePendingReview(ctx context.Context, orderID int64) error {
	order, err := s.orders.GetOrder(ctx, orderID)
	if err != nil {
		return err
	}
	if order.Status == domain.OrderStatusPendingReview {
		return appshared.ErrConflict
	}
	if order.Status != domain.OrderStatusPendingPayment {
		return appshared.ErrConflict
	}
	order.Status = domain.OrderStatusPendingReview
	order.PendingReason = ""
	if err := s.orders.UpdateOrderMeta(ctx, order); err != nil {
		return err
	}
	items, _ := s.items.ListOrderItems(ctx, order.ID)
	for _, item := range items {
		_ = s.items.UpdateOrderItemStatus(ctx, item.ID, domain.OrderItemStatusPendingReview)
	}
	if s.events != nil {
		_, _ = s.events.Publish(ctx, order.ID, "order.pending_review", map[string]any{"status": order.Status})
	}
	return nil
}
