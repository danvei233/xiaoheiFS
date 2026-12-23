package main

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	pluginv1 "xiaoheiplay/plugin/v1"
)

func TestRestrictedPurchase(t *testing.T) {
	for _, variant := range []string{"ok", "wrong account", "not empty", "wrong currency", "quote over", "missing amount", "wrong cycle", "unpaid existing", "omitted position", "wrong cart", "wrong position", "invoice over", "invoice mismatch", "wrong host", "settle unknown", "credit unknown"} {
		t.Run(variant, func(t *testing.T) {
			adds, settles, credits, lookups := 0, 0, 0, 0
			a := financeServer(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Method == "GET" && r.URL.Path == "/get_invoices" {
					lookups++
				}
				switch r.URL.Path {
				case "/user_info":
					id := 17
					if variant == "wrong account" {
						id = 18
					}
					fmt.Fprintf(w, `{"status":200,"user":{"id":%d,"credit":"58.00","currency":1}}`, id)
				case "/cart/credit":
					fmt.Fprint(w, `{"status":200,"data":{"credit":"58.00","currency":{"id":1,"code":"CNY"}}}`)
				case "/get_invoices":
					invoices := "[]"
					if variant == "unpaid existing" {
						invoices = `[{"id":23,"status":"Unpaid"}]`
					}
					fmt.Fprintf(w, `{"status":200,"data":{"invoices":%s}}`, invoices)
				case "/cart/get_shop_data":
					items := "[]"
					if adds > 0 {
						items = `[{"productid":35,"billingcycle":"monthly","qty":"1"}]`
						if variant == "wrong cart" {
							items = `[{"productid":55,"billingcycle":"monthly","qty":"1"}]`
						}
					}
					if variant == "not empty" {
						items = `[{"productid":55}]`
					}
					fmt.Fprintf(w, `{"status":200,"data":{"cart_products":%s}}`, items)
				case "/cart/get_product_config":
					fmt.Fprint(w, product376)
				case "/cart/get_total":
					if r.Method != "POST" || r.PostFormValue("configoption[545]") != "1542" || r.PostFormValue("qty") != "1" || r.PostFormValue("password") != "" {
						t.Error("bad quote")
					}
					amount, code, cycle := "58.00", "CNY", "monthly"
					switch variant {
					case "quote over":
						amount = "58.01"
					case "missing amount":
						amount = ""
					case "wrong currency":
						code = "USD"
					case "wrong cycle":
						cycle = "quarterly"
					}
					fmt.Fprintf(w, `{"status":200,"currency":{"code":%q,"id":1},"products":{"product_name":"2H4G","billingcycle":%q,"total":%q}}`, code, cycle, amount)
				case "/cart/add_to_shop":
					adds++
					if variant == "wrong position" {
						fmt.Fprint(w, `{"status":200,"data":{"i":"wrong"}}`)
						return
					}
					if variant == "omitted position" {
						fmt.Fprint(w, `{"status":200}`)
						return
					}
					fmt.Fprint(w, `{"status":200,"data":{"i":0}}`)
				case "/cart/settle":
					settles++
					if r.PostFormValue("pos[0]") != "0" {
						t.Error("wrong cart position")
					}
					if variant == "settle unknown" {
						http.Error(w, "timeout", 504)
						return
					}
					fmt.Fprint(w, `{"status":200,"data":{"invoiceid":1843210}}`)
				case "/get_invoices_detail":
					if r.URL.Query().Get("id") != "1843210" {
						t.Error("wrong invoice")
					}
					amount, id := "58.00", 1843210
					if variant == "invoice over" {
						amount = "58.01"
					}
					if variant == "invoice mismatch" {
						id = 78
					}
					fmt.Fprintf(w, `{"status":200,"data":{"detail":{"id":%d,"status":"Unpaid","subtotal":%q,"total":%q},"currency":{"id":1,"code":"CNY"},"invoice_items":[{"type":"host","rel_id":99}]}}`, id, amount, amount)
				case "/apply_credit":
					credits++
					if r.PostFormValue("invoiceid") != "1843210" || r.PostFormValue("enough") != "1" || r.PostFormValue("use_credit") != "1" {
						t.Error("wrong balance payment")
					}
					if variant == "credit unknown" {
						http.Error(w, "timeout", 504)
						return
					}
					fmt.Fprint(w, `{"status":1001,"data":{"hostid":[99]}}`)
				case "/host/header":
					pid := 35
					if variant == "wrong host" {
						pid = 40
					}
					fmt.Fprintf(w, `{"status":200,"data":{"host_data":{"id":99,"productid":%d,"domainstatus":"Pending"}}}`, pid)
				default:
					t.Errorf("unexpected request %s", r.URL.Path)
				}
			})
			enable := true
			a.core.cfg.EnableCreateHost = &enable
			a.core.cfg.Profile = "module_v1"
			a.core.cfg.ProductID = 35
			a.core.cfg.ExpectedClientID = 17
			a.core.cfg.MaxOrderCents = 5800
			c, _ := a.core.newClient()
			result, err := c.CreateHost(t.Context(), request376())
			if variant == "ok" || variant == "omitted position" {
				if err != nil || result.HostID != 99 || credits != 1 || settles != 1 || adds != 1 {
					t.Fatalf("purchase %v %v", result, err)
				}
				h, e := a.core.Health(t.Context(), &pluginv1.HealthCheckRequest{InstanceId: "test"})
				if e != nil || !strings.Contains(h.Message, "58.00") {
					t.Errorf("health %v %v", h, e)
				}
				return
			}
			if err == nil || result.HostID != 0 {
				t.Fatal("accepted unsafe order")
			}
			switch variant {
			case "credit unknown", "settle unknown":
				if settles != 1 || adds != 1 || credits > 1 || lookups < 2 {
					t.Fatalf("ambiguous operation %d/%d/%d queries %d, %v", adds, settles, credits, lookups, err)
				}
				c2, _ := a.core.newClient()
				_, _ = c2.CreateHost(t.Context(), request376())
				if adds != 1 {
					t.Error("replayed uncertain submission")
				}
			case "wrong host", "invoice over", "invoice mismatch", "wrong position", "wrong cart":
				if credits != 0 || adds != 1 {
					t.Fatalf("unsafe payment: %d, adds %d, %v", credits, adds, err)
				}
			default:
				if adds != 0 || credits != 0 || settles != 0 {
					t.Error("unexpected write")
				}
			}
		})
	}
}

func TestCheckoutLimitsMustBeBound(t *testing.T) {
	for _, raw := range []string{
		`{"max_order_cents":5800}`,
		`{"api_mode":"zjmf","zjmf_profile":"module_v1","max_order_cents":5800,"product_id":35}`,
		`{"api_mode":"zjmf","zjmf_profile":"module_v1","expected_client_id":17,"max_order_cents":5800}`,
		`{"api_mode":"zjmf","zjmf_profile":"module","expected_client_id":17,"max_order_cents":5800,"product_id":35}`,
		`{"api_mode":"zjmf","zjmf_profile":"module_v1","expected_client_id":17,"max_order_cents":-1,"product_id":35}`,
	} {
		if _, err := parseConfigWithDefaults(raw); err == nil {
			t.Errorf("accepted invalid guard: %s", raw)
		}
	}
	cfg, err := parseConfigWithDefaults(`{"api_mode":"zjmf","zjmf_profile":"module_v1","expected_client_id":17,"max_order_cents":5800,"product_id":35}`)
	if err != nil || cfg.MaxOrderCents != 5800 || cfg.ExpectedClientID != 17 {
		t.Error("valid restricted profile rejected")
	}
}

func TestAmountCentsExact(t *testing.T) {
	for _, v := range []string{"-1", "0.001", "NaN", "1e2", "92233720368547758.08", "", "58x"} {
		if _, e := amountCents(v); e == nil {
			t.Errorf("accepted %s", v)
		}
	}
	for k, v := range map[string]int64{"58": 5800, "58.1": 5810, "0.01": 1, "0.00": 0} {
		if n, e := amountCents(k); e != nil || n != v {
			t.Errorf("%s -> %d %v", k, n, e)
		}
	}
}
