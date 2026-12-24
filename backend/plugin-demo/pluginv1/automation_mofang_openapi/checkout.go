package main

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var decimalAmount = regexp.MustCompile(`^[0-9]+(\.[0-9]{1,2})?$`)

// Avoid rounding a malformed or sub-cent amount into the permitted budget.
func amountCents(v any) (int64, error) {
	raw := toString(v)
	if !decimalAmount.MatchString(raw) {
		return 0, fmt.Errorf("上游金额格式异常")
	}
	whole, fraction, _ := strings.Cut(raw, ".")
	return strconv.ParseInt(whole+(fraction + "00")[:2], 10, 64)
}

// Validate a new token before caching it, including after an auth refresh.
// Never retain the full profile (which can include API credentials).
func (c *Client) verifyAccount(ctx context.Context, token string) error {
	r, e := c.financeRequest(ctx, "/user_info", nil, token)
	if e != nil {
		return e
	}
	u := toMap(r["user"])
	if len(u) == 0 {
		u = toMap(first(payload(r), "user", "client"))
	}
	if toString(r["status"]) != "200" || toString(u["id"]) != strconv.FormatInt(c.expectedClientID, 10) {
		return fmt.Errorf("魔方财务上游客户编号不符或无法确认")
	}
	return nil
}

type balance struct {
	cents      int64
	currencyID int64
	code       string
}

func (c *Client) financeBalance(ctx context.Context) (balance, error) {
	r, e := c.financeCall(ctx, "/cart/credit", nil)
	if e != nil {
		return balance{}, e
	}
	d := payload(r)
	currency := toMap(d["currency"])
	b := balance{currencyID: toInt64(currency["id"]), code: toString(currency["code"])}
	if b.currencyID <= 0 || len(b.code) != 3 {
		return balance{}, fmt.Errorf("无法核对账户币种")
	}
	b.cents, e = amountCents(d["credit"])
	return b, e
}

func (c *Client) checkQuote(ctx context.Context, add fields, productName string) (int64, error) {
	b, e := c.financeBalance(ctx)
	if e != nil {
		return 0, e
	}
	if b.code != "CNY" || b.currencyID != toInt64(add["currencyid"]) {
		return 0, fmt.Errorf("上游账户与商品币种不符或非人民币")
	}
	args := fields{}
	for _, k := range []string{"pid", "qty", "billingcycle", "currencyid", "configoption", "customfield"} {
		args[k] = add[k]
	}
	r, e := c.financeCall(ctx, "/cart/get_total", args)
	if e != nil {
		return 0, e
	}
	p, currency := toMap(r["products"]), toMap(r["currency"])
	if toString(currency["code"]) != b.code || toInt64(currency["id"]) != b.currencyID || toString(p["billingcycle"]) != toString(add["billingcycle"]) || productName == "" || toString(p["product_name"]) != productName {
		return 0, fmt.Errorf("报价商品、周期或币种不符")
	}
	amount, e := amountCents(p["total"])
	if e != nil || amount <= 0 || amount > c.maxOrderCents || amount > b.cents {
		return 0, fmt.Errorf("报价无效、超出新购限额或余额不足")
	}
	return amount, nil
}

func (c *Client) checkEmptyCart(ctx context.Context) error {
	cart, e := c.financeCall(ctx, "/cart/get_shop_data", nil)
	if e != nil {
		return e
	}
	items, ok := payload(cart)["cart_products"].([]any)
	if !ok || len(items) != 0 {
		return fmt.Errorf("上游购物车非空或无法确认，未清空或提交")
	}
	invoices, e := c.financeCall(ctx, "/get_invoices", fields{"status": "Unpaid", "limit": 1})
	if e != nil {
		return e
	}
	rows, ok := payload(invoices)["invoices"].([]any)
	if !ok || len(rows) != 0 || toInt64(payload(invoices)["total"]) != 0 {
		return fmt.Errorf("存在待付账单或无法核实，未提交新购")
	}
	return nil
}

// With checkout=0 older versions omit the position. Accept index zero only
// when a fresh cart read confirms one line matching the approved purchase.
func (c *Client) verifyCart(ctx context.Context, pos any, cycle string) error {
	if pos != nil && toString(pos) != "0" {
		return fmt.Errorf("购物车位置不明确，未提交结算")
	}
	cart, e := c.financeCall(ctx, "/cart/get_shop_data", nil)
	if e != nil {
		return e
	}
	rows, ok := payload(cart)["cart_products"].([]any)
	if !ok || len(rows) != 1 {
		return fmt.Errorf("上游购物车未返回唯一商品")
	}
	item := toMap(rows[0])
	if toString(item["productid"]) != strconv.FormatInt(c.productID, 10) || toString(item["billingcycle"]) != cycle || item["qty"] != nil && toString(item["qty"]) != "1" {
		return fmt.Errorf("购物车中的商品、周期或数量不符")
	}
	return nil
}

// Link the invoice to a single matching finance host before debiting credit.
// The controller ID is not a finance host ID.
func (c *Client) checkInvoice(ctx context.Context, order fields, amount, currency int64) (int64, error) {
	id, e := strconv.ParseInt(toString(first(payload(order), "invoiceid", "invoice_id")), 10, 64)
	if e != nil || id <= 0 {
		return 0, fmt.Errorf("缺少可核对的账单编号")
	}
	r, e := c.financeCall(ctx, "/get_invoices_detail", fields{"id": id})
	if e != nil {
		return 0, e
	}
	d := payload(r)
	bill, cur := toMap(d["detail"]), toMap(d["currency"])
	items := toSlice(d["invoice_items"])
	if toString(bill["id"]) != strconv.FormatInt(id, 10) || toString(bill["status"]) != "Unpaid" || toString(cur["code"]) != "CNY" || toInt64(cur["id"]) != currency || len(items) != 1 || toString(toMap(items[0])["type"]) != "host" {
		return 0, fmt.Errorf("账单编号、状态、币种或项目不符")
	}
	for _, key := range []string{"total", "subtotal"} {
		cost, e := amountCents(bill[key])
		if e != nil || cost != amount {
			return 0, fmt.Errorf("账单金额与报价不符")
		}
	}
	hostID, e := strconv.ParseInt(toString(toMap(items[0])["rel_id"]), 10, 64)
	if e != nil || hostID <= 0 || ambiguousHosts(payload(order)) || financeHostID(payload(order)) > 0 && financeHostID(payload(order)) != hostID {
		return 0, fmt.Errorf("账单主机不符")
	}
	h, e := c.hostHeader(ctx, hostID)
	if e != nil || toString(first(h, "product_id", "productid", "pid")) != strconv.FormatInt(c.productID, 10) {
		return 0, fmt.Errorf("无法确认账单主机对应的商品")
	}
	return hostID, nil
}

// A timeout may arrive after the upstream committed the order. Do not replay
// the write or attribute the most recent invoice to this request.
func (c *Client) uncertainCheckout(ctx context.Context, cause error) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	r, e := c.financeCall(ctx, "/get_invoices", fields{"page": 1, "limit": 10, "order": "id", "sort": "DESC"})
	rows, ok := payload(r)["invoices"].([]any)
	if e != nil || !ok {
		return fmt.Errorf("新购结果未知，账单查询失败，禁止重试，请人工核对: %w", cause)
	}
	return fmt.Errorf("新购结果未知，已回查近期账单 %d 条，禁止重试，请人工核对: %w", len(rows), cause)
}
