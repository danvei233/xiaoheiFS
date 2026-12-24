package payment

import (
	"context"

	"fmt"
	appshared "xiaoheiplay/internal/app/shared"
)

const approvalSchemaJSON = `{"title":"人工审核","type":"object","properties":{}}`
const balanceSchemaJSON = `{"title":"余额支付","type":"object","properties":{}}`

type simpleProvider struct {
	key        string
	name       string
	schemaJSON string
}

func newApprovalProvider() *simpleProvider {
	return &simpleProvider{key: "approval", name: "人工审核", schemaJSON: approvalSchemaJSON}
}

func newBalanceProvider() *simpleProvider {
	return &simpleProvider{key: "balance", name: "余额支付", schemaJSON: balanceSchemaJSON}
}

func (p *simpleProvider) Key() string {
	return p.key
}

func (p *simpleProvider) Name() string {
	return p.name
}

func (p *simpleProvider) SchemaJSON() string {
	return p.schemaJSON
}

func (p *simpleProvider) SetConfig(configJSON string) error {
	return nil
}

func (p *simpleProvider) CreatePayment(ctx context.Context, req appshared.PaymentCreateRequest) (appshared.PaymentCreateResult, error) {
	return appshared.PaymentCreateResult{}, fmt.Errorf("provider does not create payments")
}

func (p *simpleProvider) VerifyNotify(ctx context.Context, req appshared.RawHTTPRequest) (appshared.PaymentNotifyResult, error) {
	return appshared.PaymentNotifyResult{}, fmt.Errorf("provider does not handle notify")
}
