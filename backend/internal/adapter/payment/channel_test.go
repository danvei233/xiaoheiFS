package payment

import (
	"context"
	"maps"
	"testing"

	plugins "xiaoheiplay/internal/adapter/plugins/core"
	apppayment "xiaoheiplay/internal/app/payment"
	"xiaoheiplay/internal/app/shared"
	"xiaoheiplay/internal/domain"
	"xiaoheiplay/internal/testutil"
	pluginv1 "xiaoheiplay/plugin/v1"
)

type ezChannels struct{}

func (ezChannels) List(context.Context) ([]plugins.ListItem, error) {
	item := plugins.ListItem{Category: "payment", PluginID: "ezpay", InstanceID: plugins.DefaultInstanceID, Enabled: true, Loaded: true}
	item.Capabilities.Capabilities.Payment = &shared.PluginPaymentCapability{Methods: []string{"alipay", "wxpay", "qqpay"}}
	return []plugins.ListItem{item}, nil
}
func (ezChannels) GetPaymentClient(category, id, instance string) (pluginv1.PaymentServiceClient, bool) {
	return &fixturePayments{}, category == "payment" && id == "ezpay" && instance == plugins.DefaultInstanceID
}

func TestPaymentChannelAndScenes(t *testing.T) {
	_, repo := testutil.NewTestDB(t, false)
	ctx := context.Background()
	reg := NewRegistry(repo)
	reg.grpcPlugins = ezChannels{}
	reg.SetPluginPaymentMethodRepo(repo)
	svc := apppayment.NewService(nil, nil, nil, reg, nil, nil, nil)
	channel := func(method string, enabled bool) {
		t.Helper()
		if err := repo.UpsertPluginPaymentMethod(ctx, &domain.PluginPaymentMethod{Category: "payment", PluginID: "ezpay", InstanceID: plugins.DefaultInstanceID, Method: method, Enabled: enabled}); err != nil {
			t.Fatal(err)
		}
	}
	scene := func(key, scene string, enabled bool) {
		t.Helper()
		if err := svc.UpdateProviderSceneEnabled(ctx, key, scene, enabled); err != nil {
			t.Fatal(err)
		}
	}
	check := func(scene string, want map[string]string) {
		t.Helper()
		methods, err := svc.ListUserMethodsByScene(ctx, 1, scene)
		if err != nil {
			t.Fatal(err)
		}
		got := map[string]string{}
		for _, m := range methods {
			got[m.Key] = m.Name
		}
		if len(methods) != len(want) || !maps.Equal(got, want) {
			t.Fatalf("%s got %v want %v", scene, got, want)
		}
	}
	for _, method := range []string{"alipay", "wxpay", "qqpay"} {
		channel(method, false)
	}
	scene("ezpay.alipay", "order", true)
	admin, err := svc.ListProvidersByScene(ctx, true, "order")
	if err != nil {
		t.Fatal(err)
	}
	if len(admin) != 5 {
		t.Fatalf("admin providers %d", len(admin))
	}
	for _, p := range admin {
		if p.Key == "ezpay.alipay" && (p.ChannelEnabled || !p.OrderEnabled || p.Enabled) {
			t.Fatalf("disabled channel with enabled scene: %+v", p)
		}
	}
	orders := map[string]string{"approval": "人工审核", "balance": "余额支付"}
	wallet := map[string]string{"approval": "人工审核"}
	check("order", orders)
	check("wallet", wallet)
	scene("ezpay.alipay", "wallet", false)
	channel("alipay", true)
	orders["ezpay.alipay"] = "支付宝（易支付）"
	check("order", orders)
	check("wallet", wallet)
	scene("ezpay.alipay", "wallet", true)
	scene("approval", "wallet", false)
	check("wallet", map[string]string{"ezpay.alipay": "支付宝（易支付）"})
	channel("alipay", false)
	check("wallet", map[string]string{})
	channel("alipay", true)
	check("wallet", map[string]string{"ezpay.alipay": "支付宝（易支付）"})
}
