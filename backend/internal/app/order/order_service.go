package order

import (
	"context"
	crand "crypto/rand"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/rand"
	"strings"
	"time"

	appcoupon "xiaoheiplay/internal/app/coupon"
	appshared "xiaoheiplay/internal/app/shared"
	appvps "xiaoheiplay/internal/app/vps"
	"xiaoheiplay/internal/domain"
)

const (
	defaultPortNum             = 30
	systemPasswordLength       = 10
	vncPasswordLength          = 8
	defaultOrderRenewDays      = 30
	defaultWalletOrderPageSize = 50
)

// Keep the numeric suffix accepted by payment gateways without relying on clock resolution.
func newOrderNumber(prefix string, userID int64) string {
	var b [8]byte
	crand.Read(b[:])
	return fmt.Sprintf("%s-%d-%d", prefix, userID, binary.BigEndian.Uint64(b[:])>>1)
}

type OrderService struct {
	orders      OrderRepository
	items       OrderItemRepository
	cart        CartRepository
	catalog     CatalogRepository
	images      SystemImageRepository
	billing     BillingCycleRepository
	vps         VPSRepository
	wallets     WalletRepository
	events      EventPublisher
	automation  AutomationClientResolver
	robot       RobotNotifier
	audit       AuditRepository
	users       UserRepository
	email       EmailSender
	settings    SettingsRepository
	payments    PaymentRepository
	autoLogs    AutomationLogRepository
	provision   ProvisionJobRepository
	resizeTasks ResizeTaskRepository
	messages    messageNotifier
	realname    realNameActionChecker
	pricer      userTierPricingResolver
	userTiers   userTierAutoApprover
	coupon      couponEngine
}

type messageNotifier interface {
	NotifyUser(ctx context.Context, userID int64, typ, title, content string) error
}

type realNameActionChecker interface {
	RequireAction(ctx context.Context, userID int64, action string) error
}

type OrderItemInput = appshared.OrderItemInput

type PaymentInput = appshared.PaymentInput

type CouponPreview struct {
	CouponCode string
	Original   int64
	Discount   int64
	Final      int64
}

func NewOrderService(orders OrderRepository, items OrderItemRepository, cart CartRepository, catalog CatalogRepository, images SystemImageRepository, billing BillingCycleRepository, vps VPSRepository, wallets WalletRepository, payments PaymentRepository, events EventPublisher, automation AutomationClientResolver, robot RobotNotifier, audit AuditRepository, users UserRepository, email EmailSender, settings SettingsRepository, autoLogs AutomationLogRepository, provision ProvisionJobRepository, resizeTasks ResizeTaskRepository, messages messageNotifier, realname realNameActionChecker) *OrderService {
	return &OrderService{orders: orders, items: items, cart: cart, catalog: catalog, images: images, billing: billing, vps: vps, wallets: wallets, payments: payments, events: events, automation: automation, robot: robot, audit: audit, users: users, email: email, settings: settings, autoLogs: autoLogs, provision: provision, resizeTasks: resizeTasks, messages: messages, realname: realname}
}

type userTierPricingResolver interface {
	ResolvePackagePricing(ctx context.Context, userID, packageID int64) (domain.UserTierPriceCache, int64, error)
}

type userTierAutoApprover interface {
	TryAutoApproveForUser(ctx context.Context, userID int64, reason string) error
}

type couponCheckout interface {
	CreateCouponOrderAtomic(context.Context, domain.Order, []domain.OrderItem, bool, domain.Coupon, domain.CouponProductGroup) (domain.Order, []domain.OrderItem, error)
}

func (s *OrderService) checkoutCoupon(ctx context.Context, order domain.Order, items []domain.OrderItem, cart bool, quote *appcoupon.ApplyResult) (domain.Order, []domain.OrderItem, error) {
	repo, ok := s.orders.(couponCheckout)
	if !ok {
		return domain.Order{}, nil, domain.ErrNotSupported
	}
	return repo.CreateCouponOrderAtomic(ctx, order, items, cart, quote.Coupon, quote.Group)
}

type couponEngine interface {
	PreviewDiscount(ctx context.Context, userID int64, code string, items []appcoupon.QuoteItem) (appcoupon.ApplyResult, error)
	CreateRedemption(ctx context.Context, redemption *domain.CouponRedemption) error
	MarkOrderCanceled(ctx context.Context, orderID int64) error
	MarkOrderConfirmed(ctx context.Context, orderID int64) error
}

func (s *OrderService) SetUserTierPricingResolver(resolver userTierPricingResolver) {
	s.pricer = resolver
}

func (s *OrderService) SetUserTierAutoApprover(approver userTierAutoApprover) {
	s.userTiers = approver
}

func (s *OrderService) SetCouponService(coupon couponEngine) {
	s.coupon = coupon
}

func (s *OrderService) client(ctx context.Context, goodsTypeID int64) (AutomationClient, error) {
	if s.automation == nil {
		return nil, ErrInvalidInput
	}
	return s.automation.ClientForGoodsType(ctx, goodsTypeID)
}

func (s *OrderService) CreateOrderFromCart(ctx context.Context, userID int64, currency string, idemKey string, couponCode string) (domain.Order, []domain.OrderItem, error) {
	if s.realname != nil {
		if err := s.realname.RequireAction(ctx, userID, "purchase_vps"); err != nil {
			return domain.Order{}, nil, err
		}
	}
	if idemKey != "" {
		if existing, err := s.orders.GetOrderByIdempotencyKey(ctx, userID, idemKey); err == nil {
			items, _ := s.items.ListOrderItems(ctx, existing.ID)
			return existing, items, nil
		}
	}
	items, err := s.cart.ListCartItems(ctx, userID)
	if err != nil {
		return domain.Order{}, nil, err
	}
	if len(items) == 0 {
		return domain.Order{}, nil, ErrInvalidInput
	}
	remaining := domain.MaxPurchaseUnits
	for _, entry := range items {
		qty := max(entry.Qty, 1)
		if qty > remaining {
			return domain.Order{}, nil, domain.ErrPurchaseSize
		}
		remaining -= qty
	}
	if currency == "" {
		currency = "CNY"
	}
	orderNo := newOrderNumber("ORD", userID)
	order := domain.Order{
		UserID:         userID,
		OrderNo:        orderNo,
		Source:         resolveOrderSource(ctx),
		Status:         domain.OrderStatusPendingPayment,
		TotalAmount:    0,
		Currency:       currency,
		IdempotencyKey: idemKey,
	}
	couponCode = strings.ToUpper(strings.TrimSpace(couponCode))
	quotes := make([]appcoupon.QuoteItem, 0, len(items))
	metas := make([]struct {
		PackageID int64
		SystemID  int64
		SpecJSON  string
		Months    int
		Qty       int
		UnitTotal int64
	}, 0, len(items))
	var total int64
	for _, item := range items {
		pkg, err := s.catalog.GetPackage(ctx, item.PackageID)
		if err != nil {
			return domain.Order{}, nil, err
		}
		plan, err := s.catalog.GetPlanGroup(ctx, pkg.PlanGroupID)
		if plan.UpstreamPaused {
			return domain.Order{}, nil, domain.ErrCatalogPaused
		}
		if err != nil {
			return domain.Order{}, nil, err
		}
		spec := parseCartSpecJSON(item.SpecJSON)
		if err := normalizeCartSpec(&spec); err != nil {
			return domain.Order{}, nil, err
		}
		unitTotal, unitBase, addonCore, addonMem, addonDisk, addonBW, months, err := s.priceBreakdownForPackage(ctx, userID, pkg, plan, spec)
		if err != nil {
			return domain.Order{}, nil, err
		}
		spec.DurationMonths = months
		specJSON := appshared.WithValues(mustJSON(spec), appshared.Values(pkg.ProviderValues))
		qty := item.Qty
		if qty <= 0 {
			qty = 1
		}
		metas = append(metas, struct {
			PackageID int64
			SystemID  int64
			SpecJSON  string
			Months    int
			Qty       int
			UnitTotal int64
		}{
			PackageID: item.PackageID,
			SystemID:  item.SystemID,
			SpecJSON:  specJSON,
			Months:    months,
			Qty:       qty,
			UnitTotal: unitTotal,
		})
		quotes = append(quotes, appcoupon.QuoteItem{
			PackageID:       pkg.ID,
			GoodsTypeID:     pkg.GoodsTypeID,
			RegionID:        plan.RegionID,
			PlanGroupID:     plan.ID,
			AddonCore:       spec.AddCores,
			AddonMemGB:      spec.AddMemGB,
			AddonDiskGB:     spec.AddDiskGB,
			AddonBWMbps:     spec.AddBWMbps,
			UnitBaseAmount:  unitBase,
			UnitAddonAmount: addonCore + addonMem + addonDisk + addonBW,
			UnitAddonCore:   addonCore,
			UnitAddonMem:    addonMem,
			UnitAddonDisk:   addonDisk,
			UnitAddonBW:     addonBW,
			UnitTotalAmount: unitTotal,
			Qty:             qty,
		})
		total += unitTotal * int64(qty)
	}
	order.TotalAmount = total
	var couponResult *appcoupon.ApplyResult
	if couponCode != "" {
		if s.coupon == nil {
			return domain.Order{}, nil, ErrInvalidInput
		}
		res, err := s.coupon.PreviewDiscount(ctx, userID, couponCode, quotes)
		if err != nil {
			return domain.Order{}, nil, err
		}
		couponResult = &res
		order.CouponCode = res.Coupon.Code
		order.CouponID = &res.Coupon.ID
		order.CouponDiscount = res.TotalDiscount
		if order.CouponDiscount > order.TotalAmount {
			order.CouponDiscount = order.TotalAmount
		}
		order.TotalAmount -= order.CouponDiscount
	}
	var orderItems []domain.OrderItem
	for idx, meta := range metas {
		unitAmount := meta.UnitTotal
		if couponResult != nil && idx < len(couponResult.UnitDiscount) {
			unitAmount -= couponResult.UnitDiscount[idx]
			if unitAmount < 0 {
				unitAmount = 0
			}
		}
		qty := meta.Qty
		for i := 0; i < qty; i++ {
			orderItems = append(orderItems, domain.OrderItem{
				OrderID:        order.ID,
				PackageID:      meta.PackageID,
				SystemID:       meta.SystemID,
				SpecJSON:       meta.SpecJSON,
				Qty:            1,
				Amount:         unitAmount,
				Status:         domain.OrderItemStatusPendingPayment,
				GoodsTypeID:    quotes[idx].GoodsTypeID,
				Action:         "create",
				DurationMonths: meta.Months,
			})
		}
	}

	type orderFromCartAtomicCreator interface {
		CreateOrderFromCartAtomic(ctx context.Context, order domain.Order, items []domain.OrderItem) (domain.Order, []domain.OrderItem, error)
	}
	if couponResult != nil {
		created, items, e := s.checkoutCoupon(ctx, order, orderItems, true, couponResult)
		if e != nil {
			return domain.Order{}, nil, e
		}
		order, orderItems = created, items
	} else if atomic, ok := s.orders.(orderFromCartAtomicCreator); ok {
		createdOrder, createdItems, err := atomic.CreateOrderFromCartAtomic(ctx, order, orderItems)
		if err != nil {
			return domain.Order{}, nil, err
		}
		order = createdOrder
		orderItems = createdItems
	} else {
		if err := s.orders.CreateOrder(ctx, &order); err != nil {
			return domain.Order{}, nil, err
		}
		for i := range orderItems {
			orderItems[i].OrderID = order.ID
		}
		if err := s.items.CreateOrderItems(ctx, orderItems); err != nil {
			return domain.Order{}, nil, err
		}
		if err := s.cart.ClearCart(ctx, userID); err != nil {
			return domain.Order{}, nil, err
		}
	}
	if s.events != nil {
		_, _ = s.events.Publish(ctx, order.ID, "order.pending_payment", map[string]any{
			"status": order.Status,
			"total":  order.TotalAmount,
		})
	}
	return order, orderItems, nil
}

func (s *OrderService) CreateOrderFromItems(ctx context.Context, userID int64, currency string, inputs []OrderItemInput, idemKey string, couponCode string) (domain.Order, []domain.OrderItem, error) {
	if len(inputs) == 0 {
		return domain.Order{}, nil, ErrInvalidInput
	}
	if s.realname != nil {
		if err := s.realname.RequireAction(ctx, userID, "purchase_vps"); err != nil {
			return domain.Order{}, nil, err
		}
	}
	if idemKey != "" {
		if existing, err := s.orders.GetOrderByIdempotencyKey(ctx, userID, idemKey); err == nil {
			items, _ := s.items.ListOrderItems(ctx, existing.ID)
			return existing, items, nil
		}
	}
	remaining := domain.MaxPurchaseUnits
	for _, entry := range inputs {
		qty := max(entry.Qty, 1)
		if qty > remaining {
			return domain.Order{}, nil, domain.ErrPurchaseSize
		}
		remaining -= qty
	}
	if currency == "" {
		currency = "CNY"
	}
	var total int64
	quotes := make([]appcoupon.QuoteItem, 0, len(inputs))
	metas := make([]struct {
		PackageID int64
		SystemID  int64
		SpecJSON  string
		Months    int
		Qty       int
		UnitTotal int64
	}, 0, len(inputs))
	for _, in := range inputs {
		if in.PackageID == 0 || in.SystemID == 0 {
			return domain.Order{}, nil, ErrInvalidInput
		}
		if err := normalizeCartSpec(&in.Spec); err != nil {
			return domain.Order{}, nil, err
		}
		pkg, err := s.catalog.GetPackage(ctx, in.PackageID)
		if err != nil {
			return domain.Order{}, nil, err
		}
		plan, err := s.catalog.GetPlanGroup(ctx, pkg.PlanGroupID)
		if plan.UpstreamPaused {
			return domain.Order{}, nil, domain.ErrCatalogPaused
		}
		if err != nil {
			return domain.Order{}, nil, err
		}
		unitTotal, unitBase, addonCore, addonMem, addonDisk, addonBW, months, err := s.priceBreakdownForPackage(ctx, userID, pkg, plan, in.Spec)
		if err != nil {
			return domain.Order{}, nil, err
		}
		qty := in.Qty
		if qty <= 0 {
			qty = 1
		}
		in.Spec.DurationMonths = months
		specJSON := appshared.WithValues(mustJSON(in.Spec), appshared.Values(pkg.ProviderValues))
		metas = append(metas, struct {
			PackageID int64
			SystemID  int64
			SpecJSON  string
			Months    int
			Qty       int
			UnitTotal int64
		}{
			PackageID: in.PackageID,
			SystemID:  in.SystemID,
			SpecJSON:  specJSON,
			Months:    months,
			Qty:       qty,
			UnitTotal: unitTotal,
		})
		quotes = append(quotes, appcoupon.QuoteItem{
			PackageID:       pkg.ID,
			GoodsTypeID:     pkg.GoodsTypeID,
			RegionID:        plan.RegionID,
			PlanGroupID:     plan.ID,
			AddonCore:       in.Spec.AddCores,
			AddonMemGB:      in.Spec.AddMemGB,
			AddonDiskGB:     in.Spec.AddDiskGB,
			AddonBWMbps:     in.Spec.AddBWMbps,
			UnitBaseAmount:  unitBase,
			UnitAddonAmount: addonCore + addonMem + addonDisk + addonBW,
			UnitAddonCore:   addonCore,
			UnitAddonMem:    addonMem,
			UnitAddonDisk:   addonDisk,
			UnitAddonBW:     addonBW,
			UnitTotalAmount: unitTotal,
			Qty:             qty,
		})
		total += unitTotal * int64(qty)
	}
	couponCode = strings.ToUpper(strings.TrimSpace(couponCode))
	var couponResult *appcoupon.ApplyResult
	if couponCode != "" {
		if s.coupon == nil {
			return domain.Order{}, nil, ErrInvalidInput
		}
		res, err := s.coupon.PreviewDiscount(ctx, userID, couponCode, quotes)
		if err != nil {
			return domain.Order{}, nil, err
		}
		couponResult = &res
	}
	var orderItems []domain.OrderItem
	for idx, meta := range metas {
		unitAmount := meta.UnitTotal
		if couponResult != nil && idx < len(couponResult.UnitDiscount) {
			unitAmount -= couponResult.UnitDiscount[idx]
			if unitAmount < 0 {
				unitAmount = 0
			}
		}
		for i := 0; i < meta.Qty; i++ {
			orderItems = append(orderItems, domain.OrderItem{
				OrderID:        0,
				PackageID:      meta.PackageID,
				SystemID:       meta.SystemID,
				SpecJSON:       meta.SpecJSON,
				Qty:            1,
				Amount:         unitAmount,
				Status:         domain.OrderItemStatusPendingPayment,
				GoodsTypeID:    quotes[idx].GoodsTypeID,
				Action:         "create",
				DurationMonths: meta.Months,
			})
		}
	}
	orderNo := newOrderNumber("ORD", userID)
	order := domain.Order{
		UserID:         userID,
		OrderNo:        orderNo,
		Source:         resolveOrderSource(ctx),
		Status:         domain.OrderStatusPendingPayment,
		TotalAmount:    total,
		Currency:       currency,
		IdempotencyKey: idemKey,
	}
	if couponResult != nil {
		order.CouponCode = couponResult.Coupon.Code
		order.CouponID = &couponResult.Coupon.ID
		order.CouponDiscount = couponResult.TotalDiscount
		if order.CouponDiscount > order.TotalAmount {
			order.CouponDiscount = order.TotalAmount
		}
		order.TotalAmount -= order.CouponDiscount
	}
	if couponResult != nil {
		created, items, e := s.checkoutCoupon(ctx, order, orderItems, false, couponResult)
		if e != nil {
			return domain.Order{}, nil, e
		}
		order, orderItems = created, items
	} else if repo, ok := s.orders.(interface {
		CreatePurchaseAtomic(context.Context, domain.Order, []domain.OrderItem, bool) (domain.Order, []domain.OrderItem, error)
	}); ok {
		created, items, e := repo.CreatePurchaseAtomic(ctx, order, orderItems, false)
		if e != nil {
			return domain.Order{}, nil, e
		}
		order, orderItems = created, items
	} else {
		if err := s.orders.CreateOrder(ctx, &order); err != nil {
			return domain.Order{}, nil, err
		}
		for i := range orderItems {
			orderItems[i].OrderID = order.ID
		}
		if err := s.items.CreateOrderItems(ctx, orderItems); err != nil {
			return domain.Order{}, nil, err
		}
	}
	if s.events != nil {
		_, _ = s.events.Publish(ctx, order.ID, "order.pending_payment", map[string]any{
			"status": order.Status,
			"total":  order.TotalAmount,
		})
	}
	return order, orderItems, nil
}

func (s *OrderService) PreviewCouponFromItems(ctx context.Context, userID int64, inputs []OrderItemInput, couponCode string) (CouponPreview, error) {
	if len(inputs) == 0 || strings.TrimSpace(couponCode) == "" || s.coupon == nil {
		return CouponPreview{}, ErrInvalidInput
	}
	quotes, total, err := s.buildCouponQuotesFromInputs(ctx, userID, inputs)
	if err != nil {
		return CouponPreview{}, err
	}
	res, err := s.coupon.PreviewDiscount(ctx, userID, couponCode, quotes)
	if err != nil {
		return CouponPreview{}, err
	}
	discount := res.TotalDiscount
	if discount > total {
		discount = total
	}
	return CouponPreview{
		CouponCode: res.Coupon.Code,
		Original:   total,
		Discount:   discount,
		Final:      total - discount,
	}, nil
}

func (s *OrderService) PreviewCouponFromCart(ctx context.Context, userID int64, couponCode string) (CouponPreview, error) {
	if strings.TrimSpace(couponCode) == "" || s.coupon == nil {
		return CouponPreview{}, ErrInvalidInput
	}
	items, err := s.cart.ListCartItems(ctx, userID)
	if err != nil {
		return CouponPreview{}, err
	}
	if len(items) == 0 {
		return CouponPreview{}, ErrInvalidInput
	}
	inputs := make([]OrderItemInput, 0, len(items))
	for _, item := range items {
		spec := parseCartSpecJSON(item.SpecJSON)
		inputs = append(inputs, OrderItemInput{
			PackageID: item.PackageID,
			SystemID:  item.SystemID,
			Spec:      spec,
			Qty:       item.Qty,
		})
	}
	return s.PreviewCouponFromItems(ctx, userID, inputs, couponCode)
}

func (s *OrderService) buildCouponQuotesFromInputs(ctx context.Context, userID int64, inputs []OrderItemInput) ([]appcoupon.QuoteItem, int64, error) {
	quotes := make([]appcoupon.QuoteItem, 0, len(inputs))
	var total int64
	for _, in := range inputs {
		if in.PackageID == 0 || in.SystemID == 0 {
			return nil, 0, ErrInvalidInput
		}
		if err := normalizeCartSpec(&in.Spec); err != nil {
			return nil, 0, err
		}
		pkg, err := s.catalog.GetPackage(ctx, in.PackageID)
		if err != nil {
			return nil, 0, err
		}
		plan, err := s.catalog.GetPlanGroup(ctx, pkg.PlanGroupID)
		if err != nil {
			return nil, 0, err
		}
		unitTotal, unitBase, addonCore, addonMem, addonDisk, addonBW, _, err := s.priceBreakdownForPackage(ctx, userID, pkg, plan, in.Spec)
		if err != nil {
			return nil, 0, err
		}
		qty := in.Qty
		if qty <= 0 {
			qty = 1
		}
		quotes = append(quotes, appcoupon.QuoteItem{
			PackageID:       pkg.ID,
			GoodsTypeID:     pkg.GoodsTypeID,
			RegionID:        plan.RegionID,
			PlanGroupID:     plan.ID,
			AddonCore:       in.Spec.AddCores,
			AddonMemGB:      in.Spec.AddMemGB,
			AddonDiskGB:     in.Spec.AddDiskGB,
			AddonBWMbps:     in.Spec.AddBWMbps,
			UnitBaseAmount:  unitBase,
			UnitAddonAmount: addonCore + addonMem + addonDisk + addonBW,
			UnitAddonCore:   addonCore,
			UnitAddonMem:    addonMem,
			UnitAddonDisk:   addonDisk,
			UnitAddonBW:     addonBW,
			UnitTotalAmount: unitTotal,
			Qty:             qty,
		})
		total += unitTotal * int64(qty)
	}
	return quotes, total, nil
}

func (s *OrderService) GetOrder(ctx context.Context, orderID int64, userID int64) (domain.Order, []domain.OrderItem, error) {
	order, err := s.orders.GetOrder(ctx, orderID)
	if err != nil {
		return domain.Order{}, nil, err
	}
	if order.UserID != userID {
		return domain.Order{}, nil, ErrForbidden
	}
	items, err := s.items.ListOrderItems(ctx, orderID)
	if err != nil {
		return domain.Order{}, nil, err
	}
	return order, items, nil
}

func (s *OrderService) GetOrderForAdmin(ctx context.Context, orderID int64) (domain.Order, []domain.OrderItem, error) {
	order, err := s.orders.GetOrder(ctx, orderID)
	if err != nil {
		return domain.Order{}, nil, err
	}
	items, err := s.items.ListOrderItems(ctx, orderID)
	if err != nil {
		return domain.Order{}, nil, err
	}
	return order, items, nil
}

func (s *OrderService) ListPaymentsForOrder(ctx context.Context, userID int64, orderID int64) ([]domain.OrderPayment, error) {
	if s.payments == nil {
		return nil, nil
	}
	order, err := s.orders.GetOrder(ctx, orderID)
	if err != nil {
		return nil, err
	}
	if order.UserID != userID {
		return nil, ErrForbidden
	}
	return s.payments.ListPaymentsByOrder(ctx, orderID)
}

func (s *OrderService) ListPaymentsForOrderAdmin(ctx context.Context, orderID int64) ([]domain.OrderPayment, error) {
	if s.payments == nil {
		return nil, nil
	}
	if _, err := s.orders.GetOrder(ctx, orderID); err != nil {
		return nil, err
	}
	return s.payments.ListPaymentsByOrder(ctx, orderID)
}

func (s *OrderService) SubmitPayment(ctx context.Context, userID int64, orderID int64, input PaymentInput, idemKey string) (domain.OrderPayment, error) {
	if s.payments == nil {
		return domain.OrderPayment{}, ErrInvalidInput
	}
	var err error
	input.Method, err = trimAndValidateRequired(input.Method, maxLenPaymentMethod)
	if err != nil {
		return domain.OrderPayment{}, ErrInvalidInput
	}
	input.TradeNo, err = trimAndValidateOptional(input.TradeNo, maxLenPaymentTradeNo)
	if err != nil {
		return domain.OrderPayment{}, ErrInvalidInput
	}
	input.Note, err = trimAndValidateOptional(input.Note, maxLenPaymentNote)
	if err != nil {
		return domain.OrderPayment{}, ErrInvalidInput
	}
	input.ScreenshotURL, err = trimAndValidateOptional(input.ScreenshotURL, maxLenPaymentImageURL)
	if err != nil {
		return domain.OrderPayment{}, ErrInvalidInput
	}
	order, err := s.orders.GetOrder(ctx, orderID)
	if err != nil {
		return domain.OrderPayment{}, err
	}
	if order.UserID != userID {
		return domain.OrderPayment{}, ErrForbidden
	}
	if order.Status != domain.OrderStatusPendingPayment && order.Status != domain.OrderStatusPendingReview {
		return domain.OrderPayment{}, ErrConflict
	}
	if order.TotalAmount <= 0 {
		return domain.OrderPayment{}, ErrNoPaymentRequired
	}
	if idemKey != "" {
		if existing, err := s.payments.GetPaymentByIdempotencyKey(ctx, orderID, idemKey); err == nil {
			return existing, nil
		}
	}
	if input.TradeNo != "" {
		if existing, err := s.payments.GetPaymentByTradeNo(ctx, input.TradeNo); err == nil {
			if existing.OrderID != order.ID {
				return domain.OrderPayment{}, ErrConflict
			}
			return existing, nil
		}
	}
	if order.Status != domain.OrderStatusPendingPayment {
		return domain.OrderPayment{}, ErrConflict
	}
	if order.PurchaseExpired(time.Now()) {
		return domain.OrderPayment{}, domain.ErrOrderExpired
	}
	if input.Amount <= 0 {
		return domain.OrderPayment{}, ErrInvalidInput
	}
	if input.Amount != order.TotalAmount {
		return domain.OrderPayment{}, ErrInvalidInput
	}
	if input.Currency == "" {
		input.Currency = order.Currency
	}
	if order.Currency != "" && input.Currency != order.Currency {
		return domain.OrderPayment{}, ErrInvalidInput
	}
	payment := domain.OrderPayment{
		OrderID:        order.ID,
		UserID:         userID,
		Method:         input.Method,
		Amount:         input.Amount,
		Currency:       input.Currency,
		TradeNo:        input.TradeNo,
		Note:           input.Note,
		ScreenshotURL:  input.ScreenshotURL,
		Status:         domain.PaymentStatusPendingReview,
		IdempotencyKey: idemKey,
	}
	order.Status = domain.OrderStatusPendingReview
	order.PendingReason = ""
	repo, atomic := s.orders.(interface {
		SubmitOrderProof(context.Context, *domain.OrderPayment) error
	})
	if atomic {
		if err := repo.SubmitOrderProof(ctx, &payment); err != nil {
			return domain.OrderPayment{}, err
		}
	} else {
		if err := s.payments.CreatePayment(ctx, &payment); err != nil {
			return domain.OrderPayment{}, err
		}
		if err := s.orders.UpdateOrderMeta(ctx, order); err != nil {
			return domain.OrderPayment{}, err
		}
	}
	items, _ := s.items.ListOrderItems(ctx, order.ID)
	if !atomic {
		for _, item := range items {
			_ = s.items.UpdateOrderItemStatus(ctx, item.ID, domain.OrderItemStatusPendingReview)
		}
	}
	if s.events != nil {
		_, _ = s.events.Publish(ctx, order.ID, "order.pending_review", map[string]any{
			"status": order.Status,
			"total":  order.TotalAmount,
			"payment": map[string]any{
				"method":   payment.Method,
				"amount":   payment.Amount,
				"trade_no": payment.TradeNo,
			},
		})
	}
	if s.robot != nil {
		user, _ := s.users.GetUserByID(ctx, userID)
		payload := RobotOrderPayload{
			OrderNo:    order.OrderNo,
			UserID:     userID,
			Username:   user.Username,
			Email:      user.Email,
			QQ:         user.QQ,
			Amount:     order.TotalAmount,
			Currency:   order.Currency,
			Items:      s.buildRobotItems(ctx, items),
			ApproveURL: fmt.Sprintf("/admin/orders/%d", order.ID),
		}
		_ = s.robot.NotifyOrderPending(ctx, payload)
	}
	return payment, nil
}

func (s *OrderService) CancelOrder(ctx context.Context, userID int64, orderID int64) error {
	order, err := s.orders.GetOrder(ctx, orderID)
	if err != nil {
		return err
	}
	if order.UserID != userID {
		return ErrForbidden
	}
	if order.Status != domain.OrderStatusPendingPayment && order.Status != domain.OrderStatusPendingReview {
		return ErrConflict
	}
	expected := order.Status
	order.Status = domain.OrderStatusCanceled
	if err := s.transitionOrder(ctx, order, expected); err != nil {
		return err
	}
	items, _ := s.items.ListOrderItems(ctx, order.ID)
	for _, item := range items {
		_ = s.items.UpdateOrderItemStatus(ctx, item.ID, domain.OrderItemStatusCanceled)
	}
	if s.events != nil {
		_, _ = s.events.Publish(ctx, order.ID, "order.canceled", map[string]any{"status": order.Status})
	}
	if s.coupon != nil {
		_ = s.coupon.MarkOrderCanceled(ctx, order.ID)
	}
	return nil
}

func (s *OrderService) MarkPaid(ctx context.Context, adminID int64, orderID int64, input PaymentInput) (domain.OrderPayment, error) {
	if s.payments == nil {
		return domain.OrderPayment{}, ErrInvalidInput
	}
	var err error
	input.Method, err = trimAndValidateRequired(input.Method, maxLenPaymentMethod)
	if err != nil {
		return domain.OrderPayment{}, ErrInvalidInput
	}
	input.TradeNo, err = trimAndValidateOptional(input.TradeNo, maxLenPaymentTradeNo)
	if err != nil {
		return domain.OrderPayment{}, ErrInvalidInput
	}
	input.Note, err = trimAndValidateOptional(input.Note, maxLenPaymentNote)
	if err != nil {
		return domain.OrderPayment{}, ErrInvalidInput
	}
	input.ScreenshotURL, err = trimAndValidateOptional(input.ScreenshotURL, maxLenPaymentImageURL)
	if err != nil {
		return domain.OrderPayment{}, ErrInvalidInput
	}
	order, err := s.orders.GetOrder(ctx, orderID)
	if err != nil {
		return domain.OrderPayment{}, err
	}
	if order.Status != domain.OrderStatusPendingPayment {
		return domain.OrderPayment{}, ErrConflict
	}
	if order.TotalAmount <= 0 {
		return domain.OrderPayment{}, ErrNoPaymentRequired
	}
	if input.Amount <= 0 {
		return domain.OrderPayment{}, ErrInvalidInput
	}
	if input.Amount != order.TotalAmount {
		return domain.OrderPayment{}, ErrInvalidInput
	}
	if input.Currency == "" {
		input.Currency = order.Currency
	}
	if order.Currency != "" && input.Currency != order.Currency {
		return domain.OrderPayment{}, ErrInvalidInput
	}
	payment := domain.OrderPayment{
		OrderID:       order.ID,
		UserID:        order.UserID,
		Method:        input.Method,
		Amount:        input.Amount,
		Currency:      input.Currency,
		TradeNo:       input.TradeNo,
		Note:          input.Note,
		ScreenshotURL: input.ScreenshotURL,
		Status:        domain.PaymentStatusPendingReview,
	}
	order.Status = domain.OrderStatusPendingReview
	if repo, ok := s.orders.(interface {
		SubmitOrderProof(context.Context, *domain.OrderPayment) error
	}); ok {
		if err := repo.SubmitOrderProof(ctx, &payment); err != nil {
			return domain.OrderPayment{}, err
		}
	} else {
		if err := s.payments.CreatePayment(ctx, &payment); err != nil {
			return domain.OrderPayment{}, err
		}
		order.Status = domain.OrderStatusPendingReview
		if err := s.orders.UpdateOrderMeta(ctx, order); err != nil {
			return domain.OrderPayment{}, err
		}
		items, _ := s.items.ListOrderItems(ctx, order.ID)
		for _, item := range items {
			_ = s.items.UpdateOrderItemStatus(ctx, item.ID, domain.OrderItemStatusPendingReview)
		}
	}
	if s.audit != nil {
		_ = s.audit.AddAuditLog(ctx, domain.AdminAuditLog{AdminID: adminID, Action: "order.mark_paid", TargetType: "order", TargetID: fmt.Sprintf("%d", order.ID), DetailJSON: mustJSON(map[string]any{"amount": input.Amount})})
	}
	if s.events != nil {
		_, _ = s.events.Publish(ctx, order.ID, "order.pending_review", map[string]any{"status": order.Status})
	}
	return payment, nil
}

func (s *OrderService) ListOrders(ctx context.Context, filter OrderFilter, limit, offset int) ([]domain.Order, int, error) {
	return s.orders.ListOrders(ctx, filter, limit, offset)
}

func (s *OrderService) RefreshOrder(ctx context.Context, userID int64, orderID int64) ([]domain.VPSInstance, error) {
	order, err := s.orders.GetOrder(ctx, orderID)
	if err != nil {
		return nil, err
	}
	if order.UserID != userID {
		return nil, ErrForbidden
	}
	items, err := s.items.ListOrderItems(ctx, orderID)
	if err != nil {
		return nil, err
	}
	var updated []domain.VPSInstance
	for _, item := range items {
		if item.Action != "create" {
			continue
		}
		itemCtx := WithAutomationLogContext(ctx, order.ID, item.ID)
		inst, err := s.vps.GetInstanceByOrderItem(ctx, item.ID)
		if err != nil {
			continue
		}
		hostID := parseHostID(inst.AutomationInstanceID)
		if hostID == 0 {
			continue
		}
		cli, err := s.client(itemCtx, inst.GoodsTypeID)
		if err != nil {
			continue
		}
		info, err := cli.GetHostInfo(itemCtx, hostID)
		if err != nil {
			continue
		}
		effectiveHostID := hostID
		if info.HostID > 0 {
			effectiveHostID = info.HostID
		}
		if effectiveHostID > 0 && inst.AutomationInstanceID != fmt.Sprintf("%d", effectiveHostID) {
			inst.AutomationInstanceID = fmt.Sprintf("%d", effectiveHostID)
			if info.HostName != "" {
				inst.Name = info.HostName
			}
			_ = s.vps.UpdateInstanceLocal(ctx, inst)
		}
		status := MapAutomationState(info.State)
		_ = s.vps.UpdateInstanceStatus(ctx, inst.ID, status, info.State)
		if info.RemoteIP != "" || info.PanelPassword != "" || info.VNCPassword != "" {
			_ = s.vps.UpdateInstanceAccessInfo(ctx, inst.ID, mustJSON(map[string]any{
				"remote_ip":      info.RemoteIP,
				"panel_password": info.PanelPassword,
				"vnc_password":   info.VNCPassword,
			}))
		}
		if isReadyState(info.State) {
			_ = s.items.UpdateOrderItemStatus(ctx, item.ID, domain.OrderItemStatusActive)
		}
		if inst.AutomationInstanceID != "" && item.AutomationInstanceID != inst.AutomationInstanceID {
			_ = s.items.UpdateOrderItemAutomation(ctx, item.ID, inst.AutomationInstanceID)
		}
		refreshed, _ := s.vps.GetInstance(ctx, inst.ID)
		updated = append(updated, refreshed)
	}
	s.refreshOrderStatus(ctx, order.ID)
	return updated, nil
}

func (s *OrderService) ApproveOrder(ctx context.Context, adminID int64, orderID int64) error {
	order, err := s.orders.GetOrder(ctx, orderID)
	if err != nil {
		return err
	}
	if order.Status != domain.OrderStatusPendingReview &&
		order.Status != domain.OrderStatusPendingPayment &&
		order.Status != domain.OrderStatusRejected {
		return ErrConflict
	}
	now := time.Now()
	expected := order.Status
	order.Status = domain.OrderStatusApproved
	order.ApprovedAt = &now
	if adminID > 0 {
		order.ApprovedBy = &adminID
	}
	order.RejectedReason = ""
	items, err := s.items.ListOrderItems(ctx, order.ID)
	if err != nil {
		return err
	}
	for _, item := range items {
		if item.Action != "refund" {
			continue
		}
		var spec struct {
			VPSID int64 `json:"vps_id"`
		}
		if json.Unmarshal([]byte(item.SpecJSON), &spec) != nil || spec.VPSID <= 0 || s.vps == nil {
			return ErrInvalidInput
		}
		inst, err := s.vps.GetInstance(ctx, spec.VPSID)
		if err != nil {
			return err
		}
		if inst.UserID != order.UserID {
			return ErrForbidden
		}
		if err := appshared.CheckVPSRefund(ctx, s.automation, s.capabilityPolicyGoodsTypeID(ctx, inst)); err != nil {
			return err
		}
	}
	hasResize := false
	hasNonResize := false
	var resizeTasks []*domain.ResizeTask
	if s.resizeTasks != nil {
		for _, item := range items {
			if item.Action == "resize" {
				hasResize = true
				vpsID, scheduledAt, err := parseResizeTaskSpec(item.SpecJSON)
				if err != nil {
					return err
				}
				if vpsID <= 0 {
					return ErrInvalidInput
				}
				if pending, err := s.resizeTasks.HasPendingResizeTask(ctx, vpsID); err != nil {
					return err
				} else if pending {
					return ErrResizeInProgress
				}
				resizeTasks = append(resizeTasks, &domain.ResizeTask{
					VPSID:       vpsID,
					OrderID:     order.ID,
					OrderItemID: item.ID,
					Status:      domain.ResizeTaskStatusPending,
					ScheduledAt: scheduledAt,
				})
			} else {
				hasNonResize = true
			}
		}
	} else {
		for _, item := range items {
			if item.Action == "resize" {
				hasResize = true
			} else {
				hasNonResize = true
			}
		}
	}

	if hasResize && s.resizeTasks != nil {
		if approver, ok := s.orders.(resizeOrderAtomicApprover); ok {
			if err := approver.ApproveResizeOrderWithTasks(ctx, order, items, resizeTasks, expected); err != nil {
				return err
			}
		} else {
			if err := s.transitionOrder(ctx, order, expected); err != nil {
				return err
			}
			for _, item := range items {
				_ = s.items.UpdateOrderItemStatus(ctx, item.ID, domain.OrderItemStatusApproved)
			}
			for _, task := range resizeTasks {
				if err := s.resizeTasks.CreateResizeTask(ctx, task); err != nil {
					return err
				}
			}
		}
	} else {
		if err := s.transitionOrder(ctx, order, expected); err != nil {
			return err
		}
		for _, item := range items {
			_ = s.items.UpdateOrderItemStatus(ctx, item.ID, domain.OrderItemStatusApproved)
		}
	}
	if s.payments != nil {
		pays, _ := s.payments.ListPaymentsByOrder(ctx, order.ID)
		for _, pay := range pays {
			_ = s.payments.UpdatePaymentStatus(ctx, pay.ID, domain.PaymentStatusApproved, &adminID, "")
		}
	}
	if s.audit != nil {
		_ = s.audit.AddAuditLog(ctx, domain.AdminAuditLog{AdminID: adminID, Action: "order.approve", TargetType: "order", TargetID: fmt.Sprintf("%d", order.ID), DetailJSON: "{}"})
	}
	if s.coupon != nil {
		_ = s.coupon.MarkOrderConfirmed(ctx, order.ID)
	}
	if s.events != nil {
		_, _ = s.events.Publish(ctx, order.ID, "order.approved", map[string]any{"status": domain.OrderStatusApproved})
	}
	if s.userTiers != nil {
		_ = s.userTiers.TryAutoApproveForUser(ctx, order.UserID, "order_success")
	}
	s.notifyOrderDecision(ctx, order.UserID, order.OrderNo, "order_approved", "Order Approved: {{.order.no}}", "Your order has been approved.")
	if hasResize && s.resizeTasks != nil {
		now := time.Now()
		for _, task := range resizeTasks {
			if task.ScheduledAt == nil || !task.ScheduledAt.After(now) {
				go s.executeResizeTask(context.Background(), *task)
			}
		}
		if hasNonResize {
			go s.provisionOrder(order.ID)
		}
		return nil
	}
	go s.provisionOrder(order.ID)
	return nil
}

func (s *OrderService) transitionOrder(ctx context.Context, o domain.Order, expected domain.OrderStatus) error {
	if repo, ok := s.orders.(interface {
		TransitionOrder(context.Context, domain.Order, domain.OrderStatus) error
	}); ok {
		return repo.TransitionOrder(ctx, o, expected)
	}
	return s.orders.UpdateOrderMeta(ctx, o)
}

type resizeOrderAtomicApprover interface {
	ApproveResizeOrderWithTasks(ctx context.Context, order domain.Order, items []domain.OrderItem, tasks []*domain.ResizeTask, expected domain.OrderStatus) error
}

func (s *OrderService) RetryProvision(orderID int64) error {
	ctx := context.Background()
	order, err := s.orders.GetOrder(ctx, orderID)
	if err != nil {
		return err
	}
	if (s.resizeTasks != nil || s.provision != nil) && s.items != nil {
		items, err := s.items.ListOrderItems(ctx, order.ID)
		if err != nil {
			return err
		}
		for _, item := range items {
			if item.Action == "create" {
				if repo, ok := s.provision.(interface {
					HasOpenProvision(context.Context, int64) (bool, error)
				}); ok {
					active, e := repo.HasOpenProvision(ctx, item.ID)
					if e != nil {
						return e
					}
					if active {
						return ErrConflict
					}
				}
			}
			// RetryProvision must not submit a second resize, including after a timeout.
			if item.Action == "resize" && item.Status != domain.OrderItemStatusActive {
				return ErrConflict
			}
		}
	}
	if order.Status == domain.OrderStatusFailed && s.items != nil {
		items, err := s.items.ListOrderItems(ctx, order.ID)
		if err != nil {
			return err
		}
		for _, item := range items {
			switch item.Action {
			case "renew", "emergency_renew", "resize", "refund":
				vpsID := parseOrderItemVPSID(item.SpecJSON)
				if vpsID <= 0 {
					continue
				}
				conflict, err := s.items.HasPendingRenewOrder(ctx, order.UserID, vpsID)
				if err != nil {
					return err
				}
				if conflict {
					return ErrConflict
				}
			}
		}
	}
	switch order.Status {
	case domain.OrderStatusApproved, domain.OrderStatusProvisioning, domain.OrderStatusFailed:
		go s.provisionOrder(orderID)
		return nil
	default:
		return ErrConflict
	}
}

func (s *OrderService) RejectOrder(ctx context.Context, adminID int64, orderID int64, reason string) error {
	normalizedReason, err := trimAndValidateOptional(reason, maxLenReviewReason)
	if err != nil {
		return ErrInvalidInput
	}
	order, err := s.orders.GetOrder(ctx, orderID)
	if err != nil {
		return err
	}
	if order.Status != domain.OrderStatusPendingReview &&
		order.Status != domain.OrderStatusPendingPayment &&
		order.Status != domain.OrderStatusRejected {
		return ErrConflict
	}
	expected := order.Status
	order.Status = domain.OrderStatusRejected
	order.RejectedReason = normalizedReason
	order.PendingReason = ""
	if err := s.transitionOrder(ctx, order, expected); err != nil {
		return err
	}
	items, _ := s.items.ListOrderItems(ctx, order.ID)
	for _, item := range items {
		_ = s.items.UpdateOrderItemStatus(ctx, item.ID, domain.OrderItemStatusRejected)
	}
	if s.payments != nil {
		pays, _ := s.payments.ListPaymentsByOrder(ctx, order.ID)
		for _, pay := range pays {
			_ = s.payments.UpdatePaymentStatus(ctx, pay.ID, domain.PaymentStatusRejected, &adminID, normalizedReason)
		}
	}
	if s.audit != nil {
		_ = s.audit.AddAuditLog(ctx, domain.AdminAuditLog{AdminID: adminID, Action: "order.reject", TargetType: "order", TargetID: fmt.Sprintf("%d", order.ID), DetailJSON: mustJSON(map[string]any{"reason": normalizedReason})})
	}
	if s.events != nil {
		_, _ = s.events.Publish(ctx, order.ID, "order.rejected", map[string]any{"status": domain.OrderStatusRejected, "reason": normalizedReason})
	}
	if s.coupon != nil {
		_ = s.coupon.MarkOrderCanceled(ctx, order.ID)
	}
	s.notifyOrderDecision(ctx, order.UserID, order.OrderNo, "order_rejected", "Order Rejected: {{.order.no}}", normalizedReason)
	return nil
}

func (s *OrderService) provisionOrder(orderID int64) {
	ctx := context.Background()
	order, err := s.orders.GetOrder(ctx, orderID)
	if err != nil {
		return
	}
	switch order.Status {
	case domain.OrderStatusApproved, domain.OrderStatusProvisioning, domain.OrderStatusFailed:
	default:
		return
	}
	items, err := s.items.ListOrderItems(ctx, orderID)
	if err != nil {
		return
	}
	order.Status = domain.OrderStatusProvisioning
	_ = s.orders.UpdateOrderMeta(ctx, order)
	if s.events != nil {
		_, _ = s.events.Publish(ctx, order.ID, "order.provisioning", map[string]any{"status": domain.OrderStatusProvisioning})
	}

	allActive := true
	anyProvisioning := false
	anyFailed := false
	shouldProcess := func(status domain.OrderItemStatus) bool {
		switch status {
		case domain.OrderItemStatusActive, domain.OrderItemStatusRejected, domain.OrderItemStatusCanceled:
			return false
		default:
			return true
		}
	}
	for _, item := range items {
		if !shouldProcess(item.Status) {
			if item.Status != domain.OrderItemStatusActive {
				allActive = false
			}
			continue
		}
		switch item.Action {
		case "create":
			_ = s.items.UpdateOrderItemStatus(ctx, item.ID, domain.OrderItemStatusProvisioning)
			inst, err := s.provisionItem(ctx, order, item)
			if err != nil {
				allActive = false
				if errors.Is(err, ErrProvisioning) {
					anyProvisioning = true
					continue
				}
				anyFailed = true
				_ = s.items.UpdateOrderItemStatus(ctx, item.ID, domain.OrderItemStatusFailed)
				if s.events != nil {
					_, _ = s.events.Publish(ctx, order.ID, "order.item.failed", map[string]any{"item_id": item.ID, "reason": err.Error()})
				}
				continue
			}
			_ = s.items.UpdateOrderItemStatus(ctx, item.ID, domain.OrderItemStatusActive)
			_ = s.items.UpdateOrderItemAutomation(ctx, item.ID, inst.AutomationInstanceID)
			if s.events != nil {
				_, _ = s.events.Publish(ctx, order.ID, "order.item.active", map[string]any{"item_id": item.ID, "instance_id": inst.ID})
			}
		case "renew":
			_ = s.items.UpdateOrderItemStatus(ctx, item.ID, domain.OrderItemStatusProvisioning)
			if err := s.handleRenew(ctx, item); err != nil {
				allActive = false
				anyFailed = true
				_ = s.items.UpdateOrderItemStatus(ctx, item.ID, domain.OrderItemStatusFailed)
				if s.events != nil {
					_, _ = s.events.Publish(ctx, order.ID, "order.item.failed", map[string]any{"item_id": item.ID, "reason": err.Error()})
				}
				continue
			}
			_ = s.items.UpdateOrderItemStatus(ctx, item.ID, domain.OrderItemStatusActive)
			if s.events != nil {
				_, _ = s.events.Publish(ctx, order.ID, "order.item.active", map[string]any{"item_id": item.ID})
			}
		case "emergency_renew":
			_ = s.items.UpdateOrderItemStatus(ctx, item.ID, domain.OrderItemStatusProvisioning)
			if err := s.handleEmergencyRenew(ctx, item); err != nil {
				allActive = false
				anyFailed = true
				_ = s.items.UpdateOrderItemStatus(ctx, item.ID, domain.OrderItemStatusFailed)
				if s.events != nil {
					_, _ = s.events.Publish(ctx, order.ID, "order.item.failed", map[string]any{"item_id": item.ID, "reason": err.Error()})
				}
				continue
			}
			_ = s.items.UpdateOrderItemStatus(ctx, item.ID, domain.OrderItemStatusActive)
			if s.events != nil {
				_, _ = s.events.Publish(ctx, order.ID, "order.item.active", map[string]any{"item_id": item.ID})
			}
		case "resize":
			if s.resizeTasks != nil {
				allActive = false
				anyProvisioning = true
				continue
			}
			_ = s.items.UpdateOrderItemStatus(ctx, item.ID, domain.OrderItemStatusProvisioning)
			if err := s.handleResize(ctx, item, nil, true); err != nil {
				allActive = false
				anyFailed = true
				_ = s.items.UpdateOrderItemStatus(ctx, item.ID, domain.OrderItemStatusFailed)
				if s.events != nil {
					_, _ = s.events.Publish(ctx, order.ID, "order.item.failed", map[string]any{"item_id": item.ID, "reason": err.Error()})
				}
				continue
			}
			_ = s.items.UpdateOrderItemStatus(ctx, item.ID, domain.OrderItemStatusActive)
			if s.events != nil {
				_, _ = s.events.Publish(ctx, order.ID, "order.item.active", map[string]any{"item_id": item.ID})
			}
		case "refund":
			_ = s.items.UpdateOrderItemStatus(ctx, item.ID, domain.OrderItemStatusProvisioning)
			if err := s.handleRefund(ctx, item); err != nil {
				allActive = false
				anyFailed = true
				_ = s.items.UpdateOrderItemStatus(ctx, item.ID, domain.OrderItemStatusFailed)
				if s.events != nil {
					_, _ = s.events.Publish(ctx, order.ID, "order.item.failed", map[string]any{"item_id": item.ID, "reason": err.Error()})
				}
				continue
			}
			_ = s.items.UpdateOrderItemStatus(ctx, item.ID, domain.OrderItemStatusActive)
			if s.events != nil {
				_, _ = s.events.Publish(ctx, order.ID, "order.item.active", map[string]any{"item_id": item.ID})
			}
		default:
			continue
		}
	}

	finalStatus := domain.OrderStatusActive
	if anyFailed {
		finalStatus = domain.OrderStatusFailed
	} else if !allActive || anyProvisioning {
		finalStatus = domain.OrderStatusProvisioning
	}
	order.Status = finalStatus
	_ = s.orders.UpdateOrderMeta(ctx, order)
	if s.events != nil {
		_, _ = s.events.Publish(ctx, order.ID, "order.completed", map[string]any{"status": finalStatus})
	}
	if finalStatus == domain.OrderStatusActive {
		s.notifyOrderActive(ctx, order.UserID, order.OrderNo)
		if s.messages != nil {
			_ = s.messages.NotifyUser(ctx, order.UserID, "provisioned", "VPS Provisioned", "Order "+order.OrderNo+" has been provisioned.")
		}
	} else if finalStatus == domain.OrderStatusFailed && s.messages != nil {
		_ = s.messages.NotifyUser(ctx, order.UserID, "provision_failed", "Provision Failed", "Order "+order.OrderNo+" failed to provision.")
	}
}

func (s *OrderService) provisionItem(ctx context.Context, order domain.Order, item domain.OrderItem) (domain.VPSInstance, error) {
	ctx = WithAutomationLogContext(ctx, order.ID, item.ID)
	pkg, err := s.catalog.GetPackage(ctx, item.PackageID)
	if err != nil {
		return domain.VPSInstance{}, err
	}
	cli, err := s.client(ctx, pkg.GoodsTypeID)
	if err != nil {
		return domain.VPSInstance{}, err
	}
	plan, err := s.catalog.GetPlanGroup(ctx, pkg.PlanGroupID)
	if err != nil {
		return domain.VPSInstance{}, err
	}
	img, err := s.images.GetSystemImage(ctx, item.SystemID)
	if err != nil {
		return domain.VPSInstance{}, err
	}
	var spec CartSpec
	_ = json.Unmarshal([]byte(item.SpecJSON), &spec)
	cpu := pkg.Cores + spec.AddCores
	mem := pkg.MemoryGB + spec.AddMemGB
	disk := pkg.DiskGB + spec.AddDiskGB
	bw := pkg.BandwidthMB + spec.AddBWMbps

	portNum := pkg.PortNum
	if portNum <= 0 && (pkg.Quotas == nil || !pkg.Quotas.PortSpecified) {
		portNum = defaultPortNum
	}

	hostName := fmt.Sprintf("ecs-%d-%d", order.UserID, time.Now().UnixNano())
	sysPwd := randomPass(systemPasswordLength)
	vncPwd := randomPass(vncPasswordLength)
	months := item.DurationMonths
	if months <= 0 {
		months = 1
	}
	expireAt := time.Now().AddDate(0, months, 0)
	req := AutomationCreateHostRequest{
		LineID:     plan.LineID,
		PackageID:  pkg.IntegrationPackageID,
		ImageID:    img.ImageID,
		OS:         img.Name,
		CPU:        cpu,
		MemoryGB:   mem,
		DiskGB:     disk,
		Bandwidth:  bw,
		PortNum:    portNum,
		Quotas:     pkg.Quotas,
		ExpireTime: expireAt,
		HostName:   hostName,
		SysPwd:     sysPwd,
		VNCPwd:     vncPwd,
	}
	profile, err := appshared.Profile(ctx, cli)
	if err != nil {
		return domain.VPSInstance{}, err
	}
	values, recorded := appshared.Snapshot(item.SpecJSON)
	if !recorded {
		values = appshared.Values(pkg.ProviderValues)
	}
	if err = appshared.CheckPlan(profile, values, disk); err != nil {
		return domain.VPSInstance{}, err
	}
	req.ProviderValuesJSON = appshared.WireValues(profile, values)
	item.SpecJSON = appshared.WithValues(appshared.WithValues(item.SpecJSON, values), profile.Resolve(values))
	if n, ok := profile.Resolve(values)["port_count"].(float64); ok {
		req.PortNum = int(n)
	}
	intent := domain.ProvisionJob{RequestID: appshared.NewRequestID(), Controller: appshared.Controller(cli), OrderID: order.ID, OrderItemID: item.ID, HostName: hostName, NextRunAt: time.Now().Add(2 * time.Minute)}
	if repo, ok := s.provision.(interface {
		BeginProvision(context.Context, *domain.ProvisionJob) (bool, error)
	}); ok {
		won, e := repo.BeginProvision(ctx, &intent)
		if e != nil {
			return domain.VPSInstance{}, e
		}
		if !won {
			return domain.VPSInstance{}, ErrProvisioning
		}
	}
	call, receipt := appshared.CaptureReceipt(appshared.WithRequest(ctx, intent.RequestID))
	res, err := cli.CreateHost(call, req)
	intent.UpstreamTaskID = receipt.ID
	if intent.ID > 0 && err != nil {
		if appshared.UncertainDelivery(err) {
			intent.Status = "unknown"
			if intent.Controller != "" {
				intent.Status = provisionJobStatusRetry
				intent.NextRunAt = time.Now().Add(5 * time.Second)
			}
			intent.LastError = "missing host id"
			_ = s.provision.UpdateProvisionJob(context.WithoutCancel(ctx), intent)
			return domain.VPSInstance{}, ErrProvisioning
		}
		s.finishProvisionJob(ctx, intent, "rejected")
	}
	if err != nil {
		s.logAutomation(ctx, order.ID, item.ID, "create_host", req, map[string]any{"error": err.Error()}, false, err.Error())
		return domain.VPSInstance{}, err
	}
	var hostID int64
	if res.HostID > 0 {
		hostID = res.HostID
	} else if receipt.ID == "" && intent.Controller == "" {
		hosts, _ := cli.ListHostSimple(ctx, hostName)
		for _, h := range hosts {
			if h.HostName == hostName {
				hostID = h.ID
				break
			}
		}
	}
	if hostID == 0 {
		s.logAutomation(ctx, order.ID, item.ID, "create_host", req, res.Raw, false, "host id not found")
		if intent.ID > 0 {
			intent.Status = "unknown"
			if intent.Controller != "" {
				intent.Status = provisionJobStatusRetry
				intent.NextRunAt = time.Now().Add(5 * time.Second)
			}
			intent.LastError = "missing host id"
			_ = s.provision.UpdateProvisionJob(ctx, intent)
			return domain.VPSInstance{}, ErrProvisioning
		}
		return domain.VPSInstance{}, domain.ErrHostIDNotFound
	}
	intent.HostID = hostID
	if intent.ID > 0 {
		if e := s.provision.UpdateProvisionJob(ctx, intent); e != nil {
			return domain.VPSInstance{}, ErrProvisioning
		}
	}
	var info AutomationHostInfo
	if receipt.Status == "failed" && receipt.ID == "" {
		if intent.ID > 0 {
			s.finishProvisionJob(ctx, intent, "state=11")
		}
		return domain.VPSInstance{}, domain.ErrAutomationTaskFailed
	}
	if s.provision != nil {
		if receipt.ID != "" {
			err = ErrProvisioning
		} else {
			info, err = cli.GetHostInfo(ctx, hostID)
			if err != nil || !isReadyState(info.State) || info.HostID != hostID {
				err = ErrProvisioning
			}
		}
	} else {
		info, err = s.waitHostActive(ctx, cli, hostID, 5, 6*time.Second)
	}
	if err != nil {
		if errors.Is(err, ErrProvisioning) {
			if err := s.ensureProvisioningInstance(ctx, order, item, hostID, hostName, sysPwd, vncPwd, expireAt, req); err != nil {
				return domain.VPSInstance{}, err
			}
			_ = s.items.UpdateOrderItemAutomation(ctx, item.ID, fmt.Sprintf("%d", hostID))
			if e := s.enqueueProvisionJob(ctx, order.ID, item.ID, hostID, hostName, intent); e != nil {
				return domain.VPSInstance{}, e
			}
			return domain.VPSInstance{}, ErrProvisioning
		}
		s.logAutomation(ctx, order.ID, item.ID, "hostinfo", map[string]any{"host_id": hostID}, map[string]any{"error": err.Error()}, false, err.Error())
		return domain.VPSInstance{}, err
	}
	status := MapAutomationState(info.State)
	accessInfo := mustJSON(map[string]any{
		"remote_ip":      info.RemoteIP,
		"panel_password": info.PanelPassword,
		"vnc_password":   info.VNCPassword,
		"os_password":    sysPwd,
	})
	exp := info.ExpireAt
	if exp == nil {
		exp = &expireAt
	}
	snap := s.buildVPSLocalSnapshot(ctx, order.UserID, item)
	snap.BandwidthMB = appshared.EffectiveBandwidth(req.ProviderValuesJSON, snap.BandwidthMB)
	specJSON := setCurrentPeriod(item.SpecJSON, time.Now(), *exp)
	inst := domain.VPSInstance{
		UserID:               order.UserID,
		OrderItemID:          item.ID,
		AutomationInstanceID: fmt.Sprintf("%d", hostID),
		GoodsTypeID:          pkg.GoodsTypeID,
		Name:                 info.HostName,
		Region:               snap.Region,
		RegionID:             snap.RegionID,
		LineID:               snap.LineID,
		PackageID:            snap.PackageID,
		PackageName:          snap.PackageName,
		CPU:                  snap.CPU,
		MemoryGB:             snap.MemoryGB,
		DiskGB:               snap.DiskGB,
		BandwidthMB:          snap.BandwidthMB,
		PortNum:              req.PortNum,
		MonthlyPrice:         snap.MonthlyPrice,
		SpecJSON:             specJSON,
		SystemID:             item.SystemID,
		Status:               status,
		AutomationState:      info.State,
		AdminStatus:          domain.VPSAdminStatusNormal,
		ExpireAt:             exp,
		AccessInfoJSON:       accessInfo,
	}
	if err := s.vps.CreateInstance(ctx, &inst); err != nil {
		if intent.ID > 0 {
			return domain.VPSInstance{}, ErrProvisioning
		}
		return domain.VPSInstance{}, err
	}
	if intent.ID > 0 {
		s.finishProvisionJob(ctx, intent, "")
	}
	s.logAutomation(ctx, order.ID, item.ID, "create_host", req, res.Raw, true, "ok")
	return inst, nil
}

func (s *OrderService) handleRenew(ctx context.Context, item domain.OrderItem) error {
	ctx = WithAutomationLogContext(ctx, item.OrderID, item.ID)
	var payload struct {
		VPSID          int64 `json:"vps_id"`
		RenewDays      int   `json:"renew_days"`
		DurationMonths int   `json:"duration_months"`
	}
	if err := json.Unmarshal([]byte(item.SpecJSON), &payload); err != nil {
		return err
	}
	if payload.DurationMonths > 0 {
		payload.RenewDays = payload.DurationMonths * 30
	}
	if payload.RenewDays <= 0 {
		payload.RenewDays = defaultOrderRenewDays
	}
	// Guard against time.Duration overflow: cap renewDays to the same safe
	// upper bound enforced at order creation (600 months = 18000 days).
	const maxRenewDays = 600 * 30
	if payload.RenewDays > maxRenewDays {
		return ErrInvalidInput
	}
	inst, err := s.vps.GetInstance(ctx, payload.VPSID)
	if err != nil {
		return err
	}
	hostID := parseHostID(inst.AutomationInstanceID)
	if hostID == 0 {
		return ErrInvalidInput
	}
	cli, err := s.client(ctx, inst.GoodsTypeID)
	if err != nil {
		return err
	}
	next := time.Now().Add(time.Duration(payload.RenewDays) * 24 * time.Hour)
	if inst.ExpireAt != nil && inst.ExpireAt.After(time.Now()) {
		next = inst.ExpireAt.Add(time.Duration(payload.RenewDays) * 24 * time.Hour)
	}
	if err := appvps.Renew(ctx, s.vps, cli, inst, next, inst.AdminStatus != domain.VPSAdminStatusNormal || inst.Status == domain.VPSStatusExpiredLocked); err != nil {
		s.logAutomation(ctx, item.OrderID, item.ID, "renew", map[string]any{"host_id": hostID, "next_due": next}, map[string]any{"error": err.Error()}, false, err.Error())
		return err
	}
	_ = s.vps.UpdateInstanceSpec(ctx, inst.ID, setCurrentPeriod(inst.SpecJSON, time.Now(), next))
	s.logAutomation(ctx, item.OrderID, item.ID, "renew", map[string]any{"host_id": hostID, "next_due": next}, map[string]any{"status": "ok"}, true, "ok")
	return nil
}

func (s *OrderService) handleEmergencyRenew(ctx context.Context, item domain.OrderItem) error {
	ctx = WithAutomationLogContext(ctx, item.OrderID, item.ID)
	var payload struct {
		VPSID     int64 `json:"vps_id"`
		RenewDays int   `json:"renew_days"`
	}
	if err := json.Unmarshal([]byte(item.SpecJSON), &payload); err != nil {
		return err
	}
	if payload.VPSID == 0 {
		return ErrInvalidInput
	}
	inst, err := s.vps.GetInstance(ctx, payload.VPSID)
	if err != nil {
		return err
	}
	policy := loadEmergencyRenewPolicy(ctx, s.settings)
	if !policy.Enabled {
		return ErrForbidden
	}
	if !emergencyRenewInWindow(time.Now(), inst.ExpireAt, policy.WindowDays) {
		return ErrForbidden
	}
	if inst.LastEmergencyRenewAt != nil {
		if time.Since(*inst.LastEmergencyRenewAt) < time.Duration(policy.IntervalHours)*time.Hour {
			return ErrConflict
		}
	}
	renewDays := payload.RenewDays
	if renewDays <= 0 {
		renewDays = policy.RenewDays
	}
	// Guard against time.Duration overflow: emergency renew days should be
	// a small value (configured via policy), but cap defensively.
	const maxEmergencyRenewDays = 365
	if renewDays > maxEmergencyRenewDays {
		renewDays = maxEmergencyRenewDays
	}
	hostID := parseHostID(inst.AutomationInstanceID)
	if hostID == 0 {
		return ErrInvalidInput
	}
	cli, err := s.client(ctx, inst.GoodsTypeID)
	if err != nil {
		return err
	}
	next := time.Now().Add(time.Duration(renewDays) * 24 * time.Hour)
	if inst.ExpireAt != nil && inst.ExpireAt.After(time.Now()) {
		next = inst.ExpireAt.Add(time.Duration(renewDays) * 24 * time.Hour)
	}
	if err := appvps.Renew(ctx, s.vps, cli, inst, next, inst.AdminStatus != domain.VPSAdminStatusNormal || inst.Status == domain.VPSStatusExpiredLocked); err != nil {
		s.logAutomation(ctx, item.OrderID, item.ID, "emergency_renew", map[string]any{"host_id": hostID, "next_due": next}, map[string]any{"error": err.Error()}, false, err.Error())
		return err
	}
	_ = s.vps.UpdateInstanceSpec(ctx, inst.ID, setCurrentPeriod(inst.SpecJSON, time.Now(), next))
	_ = s.vps.UpdateInstanceEmergencyRenewAt(ctx, inst.ID, time.Now())
	s.logAutomation(ctx, item.OrderID, item.ID, "emergency_renew", map[string]any{"host_id": hostID, "next_due": next}, map[string]any{"status": "ok"}, true, "ok")
	return nil
}

func (s *OrderService) handleResize(ctx context.Context, item domain.OrderItem, task *domain.ResizeTask, submit bool) error {
	ctx = WithAutomationLogContext(ctx, item.OrderID, item.ID)
	var payload struct {
		VPSID              int64    `json:"vps_id"`
		Spec               CartSpec `json:"spec"`
		TargetPackageID    int64    `json:"target_package_id"`
		TargetMonthly      *int64   `json:"target_monthly"`
		TargetCPU          int      `json:"target_cpu"`
		TargetMemGB        int      `json:"target_mem_gb"`
		TargetDiskGB       int      `json:"target_disk_gb"`
		ProviderValuesJSON *string  `json:"target_provider_values"`
		TargetBWMbps       int      `json:"target_bw_mbps"`
		ChargeAmount       int64    `json:"charge_amount"`
		RefundAmount       int64    `json:"refund_amount"`
		RefundToWallet     bool     `json:"refund_to_wallet"`
	}
	if err := json.Unmarshal([]byte(item.SpecJSON), &payload); err != nil {
		return err
	}
	inst, err := s.vps.GetInstance(ctx, payload.VPSID)
	if err != nil {
		return err
	}
	hostID := parseHostID(inst.AutomationInstanceID)
	if hostID == 0 || task != nil && (task.HostID != hostID || task.VPSID != inst.ID) {
		return ErrInvalidInput
	}
	cli, err := s.client(ctx, inst.GoodsTypeID)
	if err != nil {
		return err
	}
	cpu := payload.TargetCPU
	mem := payload.TargetMemGB
	disk := payload.TargetDiskGB
	bw := payload.TargetBWMbps
	if cpu <= 0 || mem <= 0 || bw <= 0 || disk <= 0 {
		return ErrInvalidInput
	}
	req := AutomationElasticUpdateRequest{HostID: hostID}
	if cpu > 0 {
		req.CPU = &cpu
	}
	if mem > 0 {
		req.MemoryGB = &mem
	}
	if disk > 0 {
		req.DiskGB = &disk
	}
	if bw > 0 {
		req.Bandwidth = &bw
	}
	targetPkgID := inst.PackageID
	if payload.TargetPackageID > 0 {
		targetPkgID = payload.TargetPackageID
	}
	pkg, err := s.catalog.GetPackage(ctx, targetPkgID)
	if err != nil {
		return err
	}
	if pkg.GoodsTypeID > 0 && inst.GoodsTypeID > 0 && pkg.GoodsTypeID != inst.GoodsTypeID {
		return ErrInvalidInput
	}
	profile, err := appshared.Profile(ctx, cli)
	if err != nil {
		return err
	}
	old, _ := appshared.Snapshot(inst.SpecJSON)
	next := old
	if payload.ProviderValuesJSON != nil {
		next = appshared.Values(*payload.ProviderValuesJSON)
	}
	if submit {
		if err = appshared.CheckDisk(profile, inst.DiskGB, disk); err != nil {
			return err
		}
		if err = appshared.CheckPlan(profile, next, disk); err != nil {
			return err
		}
		if err = profile.Check(old, next, profile.Shrink); err != nil {
			return err
		}
	}
	req.ProviderValuesJSON = appshared.WireValues(profile, next)
	if err := s.verifyResize(ctx, task, cli, req, submit); err != nil {
		return err
	}
	plan, _ := s.catalog.GetPlanGroup(ctx, pkg.PlanGroupID)
	inst.PackageID = pkg.ID
	inst.PackageName = pkg.Name
	inst.CPU = cpu
	inst.MemoryGB = mem
	inst.DiskGB = disk
	inst.BandwidthMB = bw
	inst.PortNum = pkg.PortNum
	inst.MonthlyPrice = pkg.Monthly
	if plan.ID > 0 {
		inst.MonthlyPrice += int64(payload.Spec.AddCores)*plan.UnitCore +
			int64(payload.Spec.AddMemGB)*plan.UnitMem +
			int64(payload.Spec.AddDiskGB)*plan.UnitDisk +
			int64(payload.Spec.AddBWMbps)*plan.UnitBW
	}
	inst.SpecJSON = appshared.ReplaceValues(mergeSpecJSON(inst.SpecJSON, payload.Spec), profile, next)
	inst.BandwidthMB = appshared.EffectiveBandwidth(req.ProviderValuesJSON, bw)
	if n, ok := profile.Resolve(next)["port_count"].(float64); ok {
		inst.PortNum = int(n)
	}
	if payload.TargetMonthly != nil {
		inst.MonthlyPrice = *payload.TargetMonthly
	}
	save := s.vps.UpdateInstanceLocal
	if repo, ok := s.vps.(interface {
		SaveVerifiedResize(context.Context, domain.VPSInstance) error
	}); ok {
		save = repo.SaveVerifiedResize
	}
	if err := save(ctx, inst); err != nil {
		return ErrProvisioning
	}
	if err := s.creditVerifiedResizeRefund(ctx, item); err != nil {
		return ErrProvisioning
	}
	s.logAutomation(ctx, item.OrderID, item.ID, "elastic_update", req, map[string]any{"status": "verified"}, true, "verified")
	return nil
}

func parseResizeTaskSpec(specJSON string) (int64, *time.Time, error) {
	if strings.TrimSpace(specJSON) == "" {
		return 0, nil, ErrInvalidInput
	}
	var payload struct {
		VPSID            int64  `json:"vps_id"`
		ScheduledAt      string `json:"scheduled_at"`
		ScheduledAtUnix  int64  `json:"scheduled_at_unix"`
		ScheduledAtEpoch int64  `json:"scheduled_at_epoch"`
	}
	if err := json.Unmarshal([]byte(specJSON), &payload); err != nil {
		return 0, nil, err
	}
	var scheduledAt *time.Time
	if payload.ScheduledAtUnix > 0 {
		t := time.Unix(payload.ScheduledAtUnix, 0)
		scheduledAt = &t
	} else if payload.ScheduledAtEpoch > 0 {
		t := time.Unix(payload.ScheduledAtEpoch, 0)
		scheduledAt = &t
	} else if strings.TrimSpace(payload.ScheduledAt) != "" {
		t, err := time.Parse(time.RFC3339, strings.TrimSpace(payload.ScheduledAt))
		if err != nil {
			return 0, nil, ErrInvalidInput
		}
		scheduledAt = &t
	}
	return payload.VPSID, scheduledAt, nil
}

func (s *OrderService) handleRefund(ctx context.Context, item domain.OrderItem) error {
	var payload struct {
		VPSID           int64  `json:"vps_id"`
		RefundAmount    int64  `json:"refund_amount"`
		RefundToWallet  bool   `json:"refund_to_wallet"`
		DeleteOnApprove bool   `json:"delete_on_approve"`
		Reason          string `json:"reason"`
	}
	if err := json.Unmarshal([]byte(item.SpecJSON), &payload); err != nil {
		return err
	}
	if payload.VPSID == 0 || payload.RefundAmount <= 0 {
		return ErrInvalidInput
	}
	if s.vps == nil || s.wallets == nil {
		return ErrInvalidInput
	}
	inst, err := s.vps.GetInstance(ctx, payload.VPSID)
	if err != nil {
		return err
	}
	if err := appshared.CheckVPSRefund(ctx, s.automation, s.capabilityPolicyGoodsTypeID(ctx, inst)); err != nil {
		return err
	}
	meta := map[string]any{
		"vps_id":            inst.ID,
		"order_id":          item.OrderID,
		"order_item_id":     item.ID,
		"refund_amount":     payload.RefundAmount,
		"refund_to_wallet":  true,
		"reason":            strings.TrimSpace(payload.Reason),
		"delete_on_approve": payload.DeleteOnApprove,
	}
	if err := s.createAndApproveWalletRefund(ctx, inst.UserID, payload.RefundAmount, strings.TrimSpace(payload.Reason), meta, "vps_refund", item.OrderID); err != nil {
		return err
	}
	if payload.DeleteOnApprove {
		return s.deleteVPSForRefund(ctx, inst)
	}
	return nil
}

func (s *OrderService) deleteVPSForRefund(ctx context.Context, inst domain.VPSInstance) error {
	if s.vps == nil || s.automation == nil {
		return ErrInvalidInput
	}
	hostID := parseHostID(inst.AutomationInstanceID)
	if hostID == 0 {
		return ErrInvalidInput
	}
	cli, err := s.client(ctx, inst.GoodsTypeID)
	if err != nil {
		return err
	}
	_, err = appvps.SubmitDelete(ctx, s.vps, cli, inst, nil, nil, func(call context.Context) error { return cli.DeleteHost(call, hostID) })
	return err
}

func (s *OrderService) createAndApproveWalletRefund(ctx context.Context, userID int64, amount int64, note string, meta map[string]any, txRefType string, txRefID int64) error {
	if amount <= 0 {
		return ErrInvalidInput
	}
	if s.wallets == nil {
		return ErrInvalidInput
	}
	walletOrders, ok := s.wallets.(WalletOrderRepository)
	if !ok {
		return ErrInvalidInput
	}
	if txRefType != "" && txRefID > 0 {
		exists, err := s.wallets.HasWalletTransaction(ctx, userID, txRefType, txRefID)
		if err != nil {
			return err
		}
		if exists {
			s.promoteRefundWalletOrderIfNeeded(ctx, walletOrders, userID, txRefID)
			return nil
		}
	}
	order := domain.WalletOrder{
		UserID:   userID,
		Type:     domain.WalletOrderRefund,
		Amount:   amount,
		Currency: "CNY",
		Status:   domain.WalletOrderPendingReview,
		Note:     strings.TrimSpace(note),
		MetaJSON: mustJSON(meta),
	}
	if err := walletOrders.CreateWalletOrder(ctx, &order); err != nil {
		return err
	}
	if _, err := s.wallets.AdjustWalletBalance(ctx, userID, amount, "credit", txRefType, txRefID, fmt.Sprintf("refund wallet order %d", order.ID)); err != nil {
		alreadyDone := false
		if txRefType != "" && txRefID > 0 {
			if exists, checkErr := s.wallets.HasWalletTransaction(ctx, userID, txRefType, txRefID); checkErr == nil && exists {
				alreadyDone = true
			}
		}
		if !alreadyDone {
			return err
		}
	}
	if err := walletOrders.UpdateWalletOrderStatus(ctx, order.ID, domain.WalletOrderApproved, nil, ""); err != nil {
		return err
	}
	if s.audit != nil {
		_ = s.audit.AddAuditLog(ctx, domain.AdminAuditLog{
			AdminID:    0,
			Action:     "wallet_order.approve",
			TargetType: "wallet_order",
			TargetID:   fmt.Sprintf("%d", order.ID),
			DetailJSON: mustJSON(map[string]any{"type": order.Type, "amount": order.Amount}),
		})
	}
	return nil
}

func (s *OrderService) promoteRefundWalletOrderIfNeeded(ctx context.Context, walletOrders WalletOrderRepository, userID int64, txRefID int64) {
	if walletOrders == nil || txRefID <= 0 {
		return
	}
	orders, _, err := walletOrders.ListWalletOrders(ctx, userID, defaultWalletOrderPageSize, 0)
	if err != nil {
		return
	}
	for _, candidate := range orders {
		if candidate.Type != domain.WalletOrderRefund || candidate.Status != domain.WalletOrderPendingReview {
			continue
		}
		meta := parseJSON(candidate.MetaJSON)
		if getInt64(meta["order_id"]) != txRefID {
			continue
		}
		_ = walletOrders.UpdateWalletOrderStatus(ctx, candidate.ID, domain.WalletOrderApproved, nil, "")
		return
	}
}

func (s *OrderService) creditVerifiedResizeRefund(ctx context.Context, item domain.OrderItem) error {
	var payload struct {
		VPSID          int64 `json:"vps_id"`
		ChargeAmount   int64 `json:"charge_amount"`
		RefundAmount   int64 `json:"refund_amount"`
		RefundToWallet bool  `json:"refund_to_wallet"`
	}
	if strings.TrimSpace(item.SpecJSON) == "" {
		return nil
	}
	if err := json.Unmarshal([]byte(item.SpecJSON), &payload); err != nil {
		return err
	}
	refundAmount := payload.RefundAmount
	if !payload.RefundToWallet {
		return nil
	}
	if payload.VPSID == 0 || refundAmount <= 0 {
		return nil
	}
	if s.vps == nil || s.wallets == nil {
		return ErrInvalidInput
	}
	inst, err := s.vps.GetInstance(ctx, payload.VPSID)
	if err != nil {
		return err
	}
	meta := map[string]any{
		"vps_id":           inst.ID,
		"order_id":         item.OrderID,
		"order_item_id":    item.ID,
		"refund_amount":    refundAmount,
		"refund_to_wallet": true,
	}
	if atomic, ok := s.wallets.(interface {
		CreditResizeRefund(context.Context, int64, domain.WalletOrder) error
	}); ok {
		return atomic.CreditResizeRefund(ctx, item.OrderID, domain.WalletOrder{UserID: inst.UserID, Type: domain.WalletOrderRefund, Amount: refundAmount, Currency: "CNY", Status: domain.WalletOrderPendingReview, Note: "resize refund", MetaJSON: mustJSON(meta)})
	}
	return s.createAndApproveWalletRefund(ctx, inst.UserID, refundAmount, "resize refund", meta, "resize_refund", item.OrderID)
}

func (s *OrderService) buildRobotItems(ctx context.Context, items []domain.OrderItem) []RobotOrderItem {
	var out []RobotOrderItem
	for _, item := range items {
		pkg, _ := s.catalog.GetPackage(ctx, item.PackageID)
		img, _ := s.images.GetSystemImage(ctx, item.SystemID)
		out = append(out, RobotOrderItem{
			PackageName: pkg.Name,
			SystemName:  img.Name,
			SpecJSON:    item.SpecJSON,
			Amount:      item.Amount,
		})
	}
	return out
}

func (s *OrderService) notifyOrderActive(ctx context.Context, userID int64, orderNo string) {
	if s.email == nil || s.settings == nil {
		return
	}
	setting, err := s.settings.GetSetting(ctx, "email_enabled")
	if err != nil || strings.ToLower(setting.ValueJSON) != "true" {
		return
	}
	user, err := s.users.GetUserByID(ctx, userID)
	if err != nil || user.Email == "" {
		return
	}
	templates, _ := s.settings.ListEmailTemplates(ctx)
	subject := "Order {{.order.no}} activated"
	body := "Your order {{.order.no}} is active."
	for _, tmpl := range templates {
		if tmpl.Name == "provision_success" && tmpl.Enabled {
			subject = tmpl.Subject
			body = tmpl.Body
			break
		}
	}
	data := map[string]any{
		"user": map[string]any{
			"id":       user.ID,
			"username": user.Username,
			"email":    user.Email,
			"qq":       user.QQ,
		},
		"order": map[string]any{
			"no": orderNo,
		},
	}
	data["site_name"] = appshared.MailSiteName(ctx, s.settings)
	subject = RenderTemplate(subject, data, false)
	body = RenderTemplate(body, data, IsHTMLContent(body))
	_ = s.email.Send(ctx, user.Email, subject, body)
}

func (s *OrderService) notifyOrderDecision(ctx context.Context, userID int64, orderNo string, tmplName string, defaultSubject string, message string) {
	if s.email == nil || s.settings == nil {
		return
	}
	setting, err := s.settings.GetSetting(ctx, "email_enabled")
	if err != nil || strings.ToLower(setting.ValueJSON) != "true" {
		return
	}
	user, err := s.users.GetUserByID(ctx, userID)
	if err != nil || user.Email == "" {
		return
	}
	templates, _ := s.settings.ListEmailTemplates(ctx)
	subject := defaultSubject
	body := message
	for _, tmpl := range templates {
		if tmpl.Name == tmplName && tmpl.Enabled {
			subject = tmpl.Subject
			body = tmpl.Body
			break
		}
	}
	data := map[string]any{
		"user": map[string]any{
			"id":       user.ID,
			"username": user.Username,
			"email":    user.Email,
			"qq":       user.QQ,
		},
		"order": map[string]any{
			"no": orderNo,
		},
		"message": message,
	}
	data["site_name"] = appshared.MailSiteName(ctx, s.settings)
	subject = RenderTemplate(subject, data, false)
	body = RenderTemplate(body, data, IsHTMLContent(body))
	_ = s.email.Send(ctx, user.Email, subject, body)
}

func (s *OrderService) priceForPackage(ctx context.Context, userID int64, packageID int64, spec CartSpec) (int64, int, error) {
	pkg, err := s.catalog.GetPackage(ctx, packageID)
	if err != nil {
		return 0, 0, err
	}
	plan, err := s.catalog.GetPlanGroup(ctx, pkg.PlanGroupID)
	if err != nil {
		return 0, 0, err
	}
	total, _, _, _, _, _, months, err := s.priceBreakdownForPackage(ctx, userID, pkg, plan, spec)
	if err != nil {
		return 0, 0, err
	}
	return total, months, nil
}

func (s *OrderService) priceBreakdownForPackage(ctx context.Context, userID int64, pkg domain.Package, plan domain.PlanGroup, spec CartSpec) (int64, int64, int64, int64, int64, int64, int, error) {
	if err := validateAddonSpec(spec, plan); err != nil {
		return 0, 0, 0, 0, 0, 0, 0, err
	}
	months, multiplier, err := resolveBillingCycle(ctx, s.billing, spec)
	if err != nil {
		return 0, 0, 0, 0, 0, 0, 0, err
	}
	baseMonthly := pkg.Monthly
	unitCore := plan.UnitCore
	unitMem := plan.UnitMem
	unitDisk := plan.UnitDisk
	unitBW := plan.UnitBW
	if s.pricer != nil && userID > 0 {
		pricing, _, err := s.pricer.ResolvePackagePricing(ctx, userID, pkg.ID)
		if err != nil {
			return 0, 0, 0, 0, 0, 0, 0, err
		}
		baseMonthly = pricing.MonthlyPrice
		unitCore = pricing.UnitCore
		unitMem = pricing.UnitMem
		unitDisk = pricing.UnitDisk
		unitBW = pricing.UnitBW
	}
	coreMonthly := int64(spec.AddCores) * unitCore
	memMonthly := int64(spec.AddMemGB) * unitMem
	diskMonthly := int64(spec.AddDiskGB) * unitDisk
	bwMonthly := int64(spec.AddBWMbps) * unitBW
	baseAmount := int64(math.Round(float64(baseMonthly) * multiplier))
	coreAmount := int64(math.Round(float64(coreMonthly) * multiplier))
	memAmount := int64(math.Round(float64(memMonthly) * multiplier))
	diskAmount := int64(math.Round(float64(diskMonthly) * multiplier))
	bwAmount := int64(math.Round(float64(bwMonthly) * multiplier))
	addonAmount := coreAmount + memAmount + diskAmount + bwAmount
	total := baseAmount + addonAmount
	return total, baseAmount, coreAmount, memAmount, diskAmount, bwAmount, months, nil
}

func resolveBillingCycle(ctx context.Context, billing BillingCycleRepository, spec CartSpec) (int, float64, error) {
	if billing == nil || spec.BillingCycleID == 0 {
		return 1, 1, nil
	}
	cycle, err := billing.GetBillingCycle(ctx, spec.BillingCycleID)
	if err != nil {
		return 0, 0, err
	}
	if !cycle.Active {
		return 0, 0, ErrInvalidInput
	}
	qty := spec.CycleQty
	if qty <= 0 {
		qty = 1
	}
	if cycle.MinQty > 0 && qty < cycle.MinQty {
		return 0, 0, ErrInvalidInput
	}
	if cycle.MaxQty > 0 && qty > cycle.MaxQty {
		return 0, 0, ErrInvalidInput
	}
	months := cycle.Months * qty
	multiplier := cycle.Multiplier * float64(qty)
	return months, multiplier, nil
}

func (s *OrderService) waitHostActive(ctx context.Context, cli AutomationClient, hostID int64, attempts int, interval time.Duration) (AutomationHostInfo, error) {
	var lastErr error
	for i := 0; i < attempts; i++ {
		info, err := cli.GetHostInfo(ctx, hostID)
		if err != nil {
			lastErr = err
		} else {
			if info.State == 2 || info.State == 3 || info.State == 10 {
				return info, nil
			}
			lastErr = ErrProvisioning
		}
		time.Sleep(interval)
	}
	if lastErr != nil {
		return AutomationHostInfo{}, lastErr
	}
	return AutomationHostInfo{}, ErrProvisioning
}

type vpsLocalSnapshot struct {
	Region       string
	RegionID     int64
	LineID       int64
	PackageID    int64
	PackageName  string
	CPU          int
	MemoryGB     int
	DiskGB       int
	BandwidthMB  int
	PortNum      int
	MonthlyPrice int64
}

func (s *OrderService) buildVPSLocalSnapshot(ctx context.Context, userID int64, item domain.OrderItem) vpsLocalSnapshot {
	snap := vpsLocalSnapshot{PackageID: item.PackageID}
	pkg, err := s.catalog.GetPackage(ctx, item.PackageID)
	if err != nil {
		return snap
	}
	snap.PackageName = pkg.Name
	snap.CPU = pkg.Cores
	snap.MemoryGB = pkg.MemoryGB
	snap.DiskGB = pkg.DiskGB
	snap.BandwidthMB = pkg.BandwidthMB
	snap.PortNum = pkg.PortNum
	snap.MonthlyPrice = pkg.Monthly
	plan, err := s.catalog.GetPlanGroup(ctx, pkg.PlanGroupID)
	if err == nil {
		snap.LineID = plan.LineID
		snap.RegionID = plan.RegionID
		unitCore := plan.UnitCore
		unitMem := plan.UnitMem
		unitDisk := plan.UnitDisk
		unitBW := plan.UnitBW
		if s.pricer != nil && userID > 0 {
			if pricing, _, err := s.pricer.ResolvePackagePricing(ctx, userID, item.PackageID); err == nil {
				snap.MonthlyPrice = pricing.MonthlyPrice
				unitCore = pricing.UnitCore
				unitMem = pricing.UnitMem
				unitDisk = pricing.UnitDisk
				unitBW = pricing.UnitBW
			}
		}
		addon := int64(0)
		var spec CartSpec
		if err := json.Unmarshal([]byte(item.SpecJSON), &spec); err == nil {
			snap.CPU += spec.AddCores
			snap.MemoryGB += spec.AddMemGB
			snap.DiskGB += spec.AddDiskGB
			snap.BandwidthMB += spec.AddBWMbps
			addon = int64(spec.AddCores)*unitCore +
				int64(spec.AddMemGB)*unitMem +
				int64(spec.AddDiskGB)*unitDisk +
				int64(spec.AddBWMbps)*unitBW
		}
		snap.MonthlyPrice += addon
		if region, err := s.catalog.GetRegion(ctx, plan.RegionID); err == nil {
			snap.Region = region.Name
		}
	}
	return snap
}

func (s *OrderService) ensureProvisioningInstance(ctx context.Context, order domain.Order, item domain.OrderItem, hostID int64, hostName, sysPwd, vncPwd string, expireAt time.Time, req AutomationCreateHostRequest) error {
	if s.vps == nil {
		return nil
	}
	access := map[string]any{
		"os_password":    sysPwd,
		"vnc_password":   vncPwd,
		"panel_password": vncPwd,
	}
	inst, err := s.vps.GetInstanceByOrderItem(ctx, item.ID)
	if err == nil {
		if hostID > 0 && inst.AutomationInstanceID != fmt.Sprintf("%d", hostID) {
			inst.AutomationInstanceID = fmt.Sprintf("%d", hostID)
			if hostName != "" {
				inst.Name = hostName
			}
			_ = s.vps.UpdateInstanceLocal(ctx, inst)
		}
		_ = s.vps.UpdateInstanceStatus(ctx, inst.ID, domain.VPSStatusProvisioning, 0)
		if inst.ExpireAt == nil {
			_ = s.vps.UpdateInstanceExpireAt(ctx, inst.ID, expireAt)
		}
		if inst.AccessInfoJSON != "" {
			var existing map[string]any
			if err := json.Unmarshal([]byte(inst.AccessInfoJSON), &existing); err == nil {
				if v, ok := existing["remote_ip"]; ok && v != "" {
					access["remote_ip"] = v
				}
				if v, ok := existing["panel_password"]; ok && v != "" {
					access["panel_password"] = v
				}
				if v, ok := existing["vnc_password"]; ok && v != "" {
					access["vnc_password"] = v
				}
				if v, ok := existing["os_password"]; ok && v != "" {
					access["os_password"] = v
				}
			}
		}
		return s.vps.UpdateInstanceAccessInfo(ctx, inst.ID, mustJSON(access))
	}
	if !errors.Is(err, ErrNotFound) {
		return err
	}
	snap := s.buildVPSLocalSnapshot(ctx, order.UserID, item)
	snap.PortNum = req.PortNum
	snap.BandwidthMB = appshared.EffectiveBandwidth(req.ProviderValuesJSON, snap.BandwidthMB)
	inst = domain.VPSInstance{
		UserID:               order.UserID,
		OrderItemID:          item.ID,
		AutomationInstanceID: fmt.Sprintf("%d", hostID),
		GoodsTypeID:          item.GoodsTypeID,
		Name:                 hostName,
		Region:               snap.Region,
		RegionID:             snap.RegionID,
		LineID:               snap.LineID,
		PackageID:            snap.PackageID,
		PackageName:          snap.PackageName,
		CPU:                  snap.CPU,
		MemoryGB:             snap.MemoryGB,
		DiskGB:               snap.DiskGB,
		BandwidthMB:          snap.BandwidthMB,
		PortNum:              snap.PortNum,
		MonthlyPrice:         snap.MonthlyPrice,
		SpecJSON:             item.SpecJSON,
		SystemID:             item.SystemID,
		Status:               domain.VPSStatusProvisioning,
		AutomationState:      0,
		AdminStatus:          domain.VPSAdminStatusNormal,
		ExpireAt:             &expireAt,
		AccessInfoJSON:       mustJSON(access),
	}
	return s.vps.CreateInstance(ctx, &inst)
}

func (s *OrderService) enqueueProvisionJob(ctx context.Context, orderID, orderItemID, hostID int64, hostName string, intent domain.ProvisionJob) error {
	job := domain.ProvisionJob{UpstreamTaskID: intent.UpstreamTaskID, RequestID: intent.RequestID, Controller: intent.Controller,
		OrderID:     orderID,
		OrderItemID: orderItemID,
		HostID:      hostID,
		HostName:    hostName,
		Status:      provisionJobStatusPending,
		Attempts:    0,
		NextRunAt:   time.Now(),
	}
	return s.provision.CreateOrUpdateProvisionJob(ctx, &job)
}

func (s *OrderService) logAutomation(ctx context.Context, orderID, orderItemID int64, action string, req any, resp any, success bool, message string) {
	if s.autoLogs == nil {
		return
	}
	if !success {
		if traceReq, traceResp, traceAction, traceMsg, ok := extractHTTPTraceFromMessage(message); ok {
			if traceReq != nil {
				req = traceReq
			}
			if traceResp != nil {
				resp = traceResp
			}
			if strings.TrimSpace(traceAction) != "" {
				action = traceAction
			}
			if strings.TrimSpace(traceMsg) != "" {
				message = traceMsg
			}
		}
	}
	requestPayload := map[string]any{
		"method":  "RPC",
		"url":     strings.TrimSpace(action),
		"headers": map[string]string{},
		"body":    req,
	}
	status := 500
	if success {
		status = 200
	}
	responsePayload := map[string]any{
		"status":      status,
		"headers":     map[string]string{},
		"duration_ms": 0,
	}
	if resp != nil {
		responsePayload["body"] = resp
		responsePayload["format"] = "json"
		responsePayload["body_json"] = resp
	} else if strings.TrimSpace(message) != "" {
		responsePayload["body"] = message
		responsePayload["format"] = "text"
	} else {
		responsePayload["body"] = map[string]any{}
		responsePayload["format"] = "json"
	}
	logEntry := domain.AutomationLog{
		OrderID:      orderID,
		OrderItemID:  orderItemID,
		Action:       action,
		RequestJSON:  mustJSON(requestPayload),
		ResponseJSON: mustJSON(responsePayload),
		Success:      success,
		Message:      message,
	}
	_ = s.autoLogs.CreateAutomationLog(ctx, &logEntry)
}

func extractHTTPTraceFromMessage(message string) (map[string]any, map[string]any, string, string, bool) {
	const marker = "http_trace="
	index := strings.LastIndex(message, marker)
	if index < 0 {
		return nil, nil, "", "", false
	}
	raw := strings.TrimSpace(message[index+len(marker):])
	if raw == "" {
		return nil, nil, "", "", false
	}
	var trace struct {
		Action   string         `json:"action"`
		Request  map[string]any `json:"request"`
		Response map[string]any `json:"response"`
		Message  string         `json:"message"`
	}
	if json.Unmarshal([]byte(raw), &trace) != nil {
		return nil, nil, "", "", false
	}
	return trace.Request, trace.Response, trace.Action, trace.Message, true
}

func parseOrderItemVPSID(specJSON string) int64 {
	if strings.TrimSpace(specJSON) == "" {
		return 0
	}
	var payload struct {
		VPSID int64 `json:"vps_id"`
	}
	if err := json.Unmarshal([]byte(specJSON), &payload); err != nil {
		return 0
	}
	return payload.VPSID
}

func randomPass(n int) string {
	letters := []rune("ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz23456789!@#$%")
	out := make([]rune, n)
	for i := range out {
		out[i] = letters[rand.Intn(len(letters))]
	}
	return string(out)
}

func (s *OrderService) CreateRenewOrder(ctx context.Context, userID int64, vpsID int64, renewDays int, durationMonths int) (domain.Order, error) {
	if s.realname != nil {
		if err := s.realname.RequireAction(ctx, userID, "renew_vps"); err != nil {
			return domain.Order{}, err
		}
	}
	inst, err := s.vps.GetInstance(ctx, vpsID)
	if err != nil {
		return domain.Order{}, err
	}
	if inst.UserID != userID {
		return domain.Order{}, ErrForbidden
	}
	if s.items != nil {
		if pending, err := s.items.HasPendingRenewOrder(ctx, userID, vpsID); err != nil {
			return domain.Order{}, err
		} else if pending {
			return domain.Order{}, fmt.Errorf("该实例已有待审批或执行中的互斥订单: %w", ErrConflict)
		}
	}
	months := durationMonths
	if months <= 0 {
		if renewDays <= 0 {
			renewDays = defaultOrderRenewDays
		}
		months = int(math.Ceil(float64(renewDays) / 30.0))
	}
	if months <= 0 {
		months = 1
	}
	// Limit months to a safe upper bound that prevents time.Duration overflow.
	// time.Duration(days)*24*time.Hour overflows when days > ~106751 (292 years).
	// We cap at 600 months (50 years) which is a reasonable business maximum
	// and stays well within time.Duration's safe range.
	const maxRenewMonths = 600
	if months > maxRenewMonths {
		return domain.Order{}, ErrInvalidInput
	}
	renewDays = months * 30
	monthlyPrice := inst.MonthlyPrice
	if monthlyPrice < 0 {
		return domain.Order{}, ErrInvalidInput
	}
	maxInt64 := int64(^uint64(0) >> 1)
	if monthlyPrice > 0 && int64(months) > maxInt64/monthlyPrice {
		return domain.Order{}, ErrInvalidInput
	}
	amount := monthlyPrice * int64(months)
	if amount < 0 {
		return domain.Order{}, ErrInvalidInput
	}
	if renewDays <= 0 {
		renewDays = defaultOrderRenewDays
	}
	orderNo := newOrderNumber("REN", userID)
	status := domain.OrderStatusPendingPayment
	itemStatus := domain.OrderItemStatusPendingPayment
	if amount == 0 {
		status = domain.OrderStatusPendingReview
		itemStatus = domain.OrderItemStatusPendingReview
	}
	order := domain.Order{
		UserID:      userID,
		OrderNo:     orderNo,
		Source:      resolveOrderSource(ctx),
		Status:      status,
		TotalAmount: amount,
		Currency:    "CNY",
	}
	if err := s.orders.CreateOrder(ctx, &order); err != nil {
		return domain.Order{}, err
	}
	item := domain.OrderItem{
		OrderID:  order.ID,
		Qty:      1,
		Amount:   amount,
		Status:   itemStatus,
		Action:   "renew",
		SpecJSON: mustJSON(map[string]any{"vps_id": vpsID, "renew_days": renewDays, "duration_months": months}),
	}
	if err := s.items.CreateOrderItems(ctx, []domain.OrderItem{item}); err != nil {
		return domain.Order{}, err
	}
	if s.events != nil {
		eventName := "order.pending_payment"
		if status == domain.OrderStatusPendingReview {
			eventName = "order.pending_review"
		}
		_, _ = s.events.Publish(ctx, order.ID, eventName, map[string]any{"status": order.Status, "total": amount})
	}
	if amount == 0 {
		if err := s.ApproveOrder(ctx, 0, order.ID); err != nil {
			return domain.Order{}, err
		}
		if updated, err := s.orders.GetOrder(ctx, order.ID); err == nil {
			order = updated
		}
	}
	return order, nil
}

func (s *OrderService) CreateEmergencyRenewOrder(ctx context.Context, userID int64, vpsID int64) (domain.Order, error) {
	if s.realname != nil {
		if err := s.realname.RequireAction(ctx, userID, "renew_vps"); err != nil {
			return domain.Order{}, err
		}
	}
	if s.settings == nil {
		return domain.Order{}, ErrInvalidInput
	}
	policy := loadEmergencyRenewPolicy(ctx, s.settings)
	if !policy.Enabled {
		return domain.Order{}, ErrForbidden
	}
	inst, err := s.vps.GetInstance(ctx, vpsID)
	if err != nil {
		return domain.Order{}, err
	}
	if inst.UserID != userID {
		return domain.Order{}, ErrForbidden
	}
	if !emergencyRenewInWindow(time.Now(), inst.ExpireAt, policy.WindowDays) {
		return domain.Order{}, ErrForbidden
	}
	if inst.LastEmergencyRenewAt != nil {
		if time.Since(*inst.LastEmergencyRenewAt) < time.Duration(policy.IntervalHours)*time.Hour {
			return domain.Order{}, ErrConflict
		}
	}
	if s.items != nil {
		if pending, err := s.items.HasPendingRenewOrder(ctx, userID, vpsID); err != nil {
			return domain.Order{}, err
		} else if pending {
			return domain.Order{}, ErrConflict
		}
	}
	orderNo := newOrderNumber("EMR", userID)
	order := domain.Order{
		UserID:      userID,
		OrderNo:     orderNo,
		Source:      resolveOrderSource(ctx),
		Status:      domain.OrderStatusPendingReview,
		TotalAmount: 0,
		Currency:    "CNY",
	}
	if err := s.orders.CreateOrder(ctx, &order); err != nil {
		return domain.Order{}, err
	}
	item := domain.OrderItem{
		OrderID:  order.ID,
		Qty:      1,
		Amount:   0,
		Status:   domain.OrderItemStatusPendingReview,
		Action:   "emergency_renew",
		SpecJSON: mustJSON(map[string]any{"vps_id": vpsID, "renew_days": policy.RenewDays}),
	}
	if err := s.items.CreateOrderItems(ctx, []domain.OrderItem{item}); err != nil {
		return domain.Order{}, err
	}
	if s.events != nil {
		_, _ = s.events.Publish(ctx, order.ID, "order.pending_review", map[string]any{"status": order.Status, "total": 0})
	}
	if err := s.ApproveOrder(ctx, 0, order.ID); err != nil {
		return domain.Order{}, err
	}
	updated, err := s.orders.GetOrder(ctx, order.ID)
	if err != nil {
		return order, nil
	}
	return updated, nil
}

func (s *OrderService) capabilityPolicyGoodsTypeID(ctx context.Context, inst domain.VPSInstance) int64 {
	if inst.GoodsTypeID > 0 {
		return inst.GoodsTypeID
	}
	if s.catalog == nil || inst.PackageID <= 0 {
		return 0
	}
	pkg, err := s.catalog.GetPackage(ctx, inst.PackageID)
	if err != nil {
		return 0
	}
	return pkg.GoodsTypeID
}

func (s *OrderService) CreateResizeOrder(ctx context.Context, userID int64, vpsID int64, spec *CartSpec, targetPackageID int64, resetAddons bool, scheduledAt *time.Time) (domain.Order, ResizeQuote, error) {
	if s.realname != nil {
		if err := s.realname.RequireAction(ctx, userID, "resize_vps"); err != nil {
			return domain.Order{}, ResizeQuote{}, err
		}
	}
	resizeDefault := true
	if v, ok := getSettingBool(ctx, s.settings, "resize_enabled"); ok {
		resizeDefault = v
	}
	if scheduledAt != nil {
		if v, ok := getSettingBool(ctx, s.settings, "resize_scheduled_enabled"); ok && !v {
			return domain.Order{}, ResizeQuote{}, ErrForbidden
		}
	}
	inst, err := s.vps.GetInstance(ctx, vpsID)
	if err != nil {
		return domain.Order{}, ResizeQuote{}, err
	}
	policy := loadCapabilityPolicy(ctx, s.settings, s.capabilityPolicyGoodsTypeID(ctx, inst))
	if policy.ResizeEnabled != nil {
		resizeDefault = *policy.ResizeEnabled
	}
	if !isResizeAllowed(inst, resizeDefault) {
		return domain.Order{}, ResizeQuote{}, ErrResizeDisabled
	}
	if inst.UserID != userID {
		return domain.Order{}, ResizeQuote{}, ErrForbidden
	}
	if s.items != nil {
		if pending, err := s.items.HasPendingResizeOrder(ctx, userID, vpsID); err != nil {
			return domain.Order{}, ResizeQuote{}, err
		} else if pending {
			return domain.Order{}, ResizeQuote{}, ErrResizeInProgress
		}
	}
	if s.resizeTasks != nil {
		if pending, err := s.resizeTasks.HasPendingResizeTask(ctx, vpsID); err != nil {
			return domain.Order{}, ResizeQuote{}, err
		} else if pending {
			return domain.Order{}, ResizeQuote{}, ErrResizeInProgress
		}
	}
	if inst.ExpireAt != nil && !inst.ExpireAt.After(time.Now()) {
		return domain.Order{}, ResizeQuote{}, ErrForbidden
	}
	quote, targetSpec, err := s.quoteResize(ctx, inst, spec, targetPackageID, resetAddons)
	if err != nil {
		return domain.Order{}, ResizeQuote{}, err
	}
	amount := quote.ChargeAmount
	orderNo := newOrderNumber("UPG", userID)
	status := domain.OrderStatusPendingPayment
	itemStatus := domain.OrderItemStatusPendingPayment
	if amount <= 0 {
		status = domain.OrderStatusPendingReview
		itemStatus = domain.OrderItemStatusPendingReview
	}
	order := domain.Order{
		UserID:      userID,
		OrderNo:     orderNo,
		Source:      resolveOrderSource(ctx),
		Status:      status,
		TotalAmount: amount,
		Currency:    "CNY",
	}
	if err := s.orders.CreateOrder(ctx, &order); err != nil {
		return domain.Order{}, ResizeQuote{}, err
	}
	specPayload := quote.ToPayload(vpsID, targetSpec)
	if scheduledAt != nil && !scheduledAt.IsZero() {
		specPayload["scheduled_at"] = scheduledAt.UTC().Format(time.RFC3339)
	}
	item := domain.OrderItem{
		OrderID:  order.ID,
		Qty:      1,
		Amount:   amount,
		Status:   itemStatus,
		Action:   "resize",
		SpecJSON: mustJSON(specPayload),
	}
	if err := s.items.CreateOrderItems(ctx, []domain.OrderItem{item}); err != nil {
		return domain.Order{}, ResizeQuote{}, err
	}
	if s.events != nil {
		eventName := "order.pending_payment"
		if status == domain.OrderStatusPendingReview {
			eventName = "order.pending_review"
		}
		_, _ = s.events.Publish(ctx, order.ID, eventName, map[string]any{"status": order.Status, "total": amount})
	}
	if amount <= 0 {
		if err := s.ApproveOrder(ctx, 0, order.ID); err != nil {
			return domain.Order{}, ResizeQuote{}, err
		}
		if updated, err := s.orders.GetOrder(ctx, order.ID); err == nil {
			order = updated
		}
	}
	return order, quote, nil
}

func (s *OrderService) CreateRefundOrder(ctx context.Context, userID int64, vpsID int64, reason string) (domain.Order, int64, error) {
	if userID == 0 || vpsID == 0 {
		return domain.Order{}, 0, ErrInvalidInput
	}
	reason, err := trimAndValidateRequired(reason, maxLenRefundReason)
	if err != nil {
		return domain.Order{}, 0, ErrInvalidInput
	}
	if s.vps == nil || s.items == nil || s.orders == nil || s.wallets == nil {
		return domain.Order{}, 0, ErrInvalidInput
	}
	inst, err := s.vps.GetInstance(ctx, vpsID)
	if err != nil {
		return domain.Order{}, 0, err
	}
	refundDefault := true
	if v, ok := getSettingBool(ctx, s.settings, "refund_enabled"); ok {
		refundDefault = v
	}
	pkgPolicy := loadCapabilityPolicy(ctx, s.settings, s.capabilityPolicyGoodsTypeID(ctx, inst))
	if pkgPolicy.RefundEnabled != nil {
		refundDefault = *pkgPolicy.RefundEnabled
	}
	if !refundDefault || !isRefundAllowed(inst, refundDefault) {
		return domain.Order{}, 0, ErrForbidden
	}
	if inst.UserID != userID {
		return domain.Order{}, 0, ErrForbidden
	}
	if err := appshared.CheckVPSRefund(ctx, s.automation, s.capabilityPolicyGoodsTypeID(ctx, inst)); err != nil {
		return domain.Order{}, 0, err
	}
	if pending, err := s.items.HasPendingResizeOrder(ctx, userID, vpsID); err != nil {
		return domain.Order{}, 0, err
	} else if pending {
		return domain.Order{}, 0, ErrConflict
	}
	if s.resizeTasks != nil {
		if pending, err := s.resizeTasks.HasPendingResizeTask(ctx, vpsID); err != nil {
			return domain.Order{}, 0, err
		} else if pending {
			return domain.Order{}, 0, ErrConflict
		}
	}
	item, err := s.items.GetOrderItem(ctx, inst.OrderItemID)
	if err != nil {
		return domain.Order{}, 0, err
	}
	refundPolicy := loadRefundPolicy(ctx, s.settings)
	baseAmount := inst.MonthlyPrice
	if baseAmount <= 0 {
		baseAmount = item.Amount
	}
	amount := calculateRefundAmountForAmount(inst, baseAmount, refundPolicy)
	if amount <= 0 {
		return domain.Order{}, 0, ErrForbidden
	}
	orderNo := newOrderNumber("REF", userID)
	order := domain.Order{
		UserID:         userID,
		OrderNo:        orderNo,
		Source:         resolveOrderSource(ctx),
		Status:         domain.OrderStatusPendingReview,
		TotalAmount:    -amount,
		Currency:       "CNY",
		PendingReason:  strings.TrimSpace(reason),
		RejectedReason: "",
	}
	if err := s.orders.CreateOrder(ctx, &order); err != nil {
		return domain.Order{}, 0, err
	}
	specPayload := map[string]any{
		"vps_id":            inst.ID,
		"refund_amount":     amount,
		"refund_to_wallet":  true,
		"reason":            strings.TrimSpace(reason),
		"delete_on_approve": true,
	}
	refundItem := domain.OrderItem{
		OrderID:  order.ID,
		Qty:      1,
		Amount:   -amount,
		Status:   domain.OrderItemStatusPendingReview,
		Action:   "refund",
		SpecJSON: mustJSON(specPayload),
	}
	if err := s.items.CreateOrderItems(ctx, []domain.OrderItem{refundItem}); err != nil {
		// Keep refund creation atomic at service level: if item creation fails,
		// remove the just-created order to avoid orphan orders.
		if delErr := s.orders.DeleteOrder(ctx, order.ID); delErr != nil {
			return domain.Order{}, 0, fmt.Errorf("create refund item failed: %w; rollback order failed: %v", err, delErr)
		}
		return domain.Order{}, 0, err
	}
	if !refundPolicy.RequireApproval || resolveOrderSource(ctx) == OrderSourceUserAPIKey {
		if err := s.ApproveOrder(ctx, 0, order.ID); err != nil {
			return domain.Order{}, 0, err
		}
		if updated, err := s.orders.GetOrder(ctx, order.ID); err == nil {
			order = updated
		}
	}
	if s.events != nil && order.Status == domain.OrderStatusPendingReview {
		_, _ = s.events.Publish(ctx, order.ID, "order.pending_review", map[string]any{"status": order.Status, "total": order.TotalAmount})
	}
	return order, amount, nil
}

func setCurrentPeriod(specJSON string, start, end time.Time) string {
	payload := map[string]any{}
	if strings.TrimSpace(specJSON) != "" {
		_ = json.Unmarshal([]byte(specJSON), &payload)
	}
	payload["current_period_start"] = start.UTC().Format(time.RFC3339)
	payload["current_period_end"] = end.UTC().Format(time.RFC3339)
	return mustJSON(payload)
}

func mergeSpecJSON(existing string, spec CartSpec) string {
	payload := map[string]any{}
	if strings.TrimSpace(existing) != "" {
		_ = json.Unmarshal([]byte(existing), &payload)
	}
	payload["add_cores"] = spec.AddCores
	payload["add_mem_gb"] = spec.AddMemGB
	payload["add_disk_gb"] = spec.AddDiskGB
	payload["add_bw_mbps"] = spec.AddBWMbps
	if spec.DurationMonths > 0 {
		payload["duration_months"] = spec.DurationMonths
	}
	return mustJSON(payload)
}

func (s *OrderService) QuoteResizeOrder(ctx context.Context, userID int64, vpsID int64, spec *CartSpec, targetPackageID int64, resetAddons bool) (ResizeQuote, CartSpec, error) {
	if s.realname != nil {
		if err := s.realname.RequireAction(ctx, userID, "resize_vps"); err != nil {
			return ResizeQuote{}, CartSpec{}, err
		}
	}
	resizeDefault := true
	if v, ok := getSettingBool(ctx, s.settings, "resize_enabled"); ok {
		resizeDefault = v
	}
	inst, err := s.vps.GetInstance(ctx, vpsID)
	if err != nil {
		return ResizeQuote{}, CartSpec{}, err
	}
	policy := loadCapabilityPolicy(ctx, s.settings, s.capabilityPolicyGoodsTypeID(ctx, inst))
	if policy.ResizeEnabled != nil {
		resizeDefault = *policy.ResizeEnabled
	}
	if !isResizeAllowed(inst, resizeDefault) {
		return ResizeQuote{}, CartSpec{}, ErrResizeDisabled
	}
	if inst.UserID != userID {
		return ResizeQuote{}, CartSpec{}, ErrForbidden
	}
	if s.items != nil {
		if pending, err := s.items.HasPendingResizeOrder(ctx, userID, vpsID); err != nil {
			return ResizeQuote{}, CartSpec{}, err
		} else if pending {
			return ResizeQuote{}, CartSpec{}, ErrResizeInProgress
		}
	}
	if s.resizeTasks != nil {
		if pending, err := s.resizeTasks.HasPendingResizeTask(ctx, vpsID); err != nil {
			return ResizeQuote{}, CartSpec{}, err
		} else if pending {
			return ResizeQuote{}, CartSpec{}, ErrResizeInProgress
		}
	}
	if inst.ExpireAt != nil && !inst.ExpireAt.After(time.Now()) {
		return ResizeQuote{}, CartSpec{}, ErrForbidden
	}
	return s.quoteResize(ctx, inst, spec, targetPackageID, resetAddons)
}

func (s *OrderService) ExpireUnpaidPurchases(ctx context.Context, limit int) (int, error) {
	repo, ok := s.orders.(interface {
		ExpireUnpaidPurchases(context.Context, time.Time, int) ([]int64, error)
	})
	if !ok {
		return 0, domain.ErrNotSupported
	}
	ids, err := repo.ExpireUnpaidPurchases(ctx, time.Now().Add(-domain.PurchaseLifetime), limit)
	if err != nil {
		return 0, err
	}
	if s.events != nil {
		for _, id := range ids {
			_, _ = s.events.Publish(ctx, id, "order.canceled", map[string]any{"status": domain.OrderStatusCanceled, "reason": "payment_timeout"})
		}
	}
	return len(ids), nil
}
