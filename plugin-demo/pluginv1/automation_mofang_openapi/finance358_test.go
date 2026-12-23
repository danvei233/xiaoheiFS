package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	p "xiaoheiplay/plugin/v1"
)

func financeServer(t *testing.T, handle http.HandlerFunc) *automationServer {
	t.Helper()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/zjmf_api_login" {
			fmt.Fprint(w, `{"status":200,"jwt":"fixture"}`)
			return
		}
		if r.Header.Get("Authorization") != "Bearer fixture" {
			t.Error("missing token")
		}
		handle(w, r)
	}))
	t.Cleanup(s.Close)
	return &automationServer{core: &coreServer{cfg: config{Mode: "zjmf", Profile: "module", BaseURL: s.URL, Account: "agent", APIPassword: "fixture"}}}
}

func TestFinance358HostSearchAndPagination(t *testing.T) {
	for _, variant := range []string{"normal", "ambiguous invoice", "repeated page", "truncated", "changed sum"} {
		t.Run(variant, func(t *testing.T) {
			a := financeServer(t, func(w http.ResponseWriter, r *http.Request) {
				q := r.URL.Query()
				if r.Method != "GET" || r.URL.Path != "/host/list" || q.Get("type") != "list" {
					t.Errorf("unexpected %s %s", r.Method, r.URL)
				}
				if q.Get("search") == "vm+A & B" {
					fmt.Fprint(w, `{"status":200,"data":{"list":[{"id":42,"domain":"vm+A & B"}],"sum":"1"}}`)
					return
				}
				switch q.Get("page") {
				case "1":
					invoice := 17
					if variant == "ambiguous invoice" {
						invoice = 16
					}
					fmt.Fprintf(w, `{"status":200,"data":{"page":1,"limit":1,"sum":"2","max_page":2,"list":[{"id":54,"invoice_id":%d}]}}`, invoice)
				case "2":
					switch variant {
					case "repeated page":
						fmt.Fprint(w, `{"status":200,"data":{"page":2,"sum":2,"list":[{"id":54,"invoice_id":17}]}}`)
					case "truncated":
						fmt.Fprint(w, `{"status":200,"data":{"page":2,"sum":2,"list":[]}}`)
					case "changed sum":
						fmt.Fprint(w, `{"status":200,"data":{"page":2,"sum":3,"list":[{"id":42,"invoice_id":16}]}}`)
					default:
						fmt.Fprint(w, `{"status":200,"data":{"page":2,"sum":2,"max_page":1,"list":[{"id":42,"invoice_id":16}]}}`)
					}
				default:
					t.Error("unbounded list")
					http.Error(w, "stop", 400)
				}
			})
			ctx := t.Context()
			got, err := a.QueryTask(ctx, &p.QueryTaskRequest{TaskId: "zjmf-invoice:16"})
			if variant != "normal" {
				if err == nil {
					t.Fatalf("unsafe invoice match: %v", got)
				}
				return
			}
			if err != nil || got.HostId != 42 || got.TaskStatus != "succeeded" {
				t.Errorf("page 2: %v %v", got, err)
			}
			c, _ := a.core.newClient()
			hosts, err := c.ListHostSimple(ctx, "vm+A & B")
			if err != nil || len(hosts) != 1 || hosts[0].ID != 42 {
				t.Errorf("search: %v %v", hosts, err)
			}
		})
	}
}

func TestFinance358CancelReceipt(t *testing.T) {
	for _, kind := range []string{"Immediate", "Endofbilling"} {
		t.Run(kind, func(t *testing.T) {
			cancels := 0
			a := financeServer(t, func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/host/cancel":
					cancels++
					if r.Method != "POST" || r.PostFormValue("type") != kind || r.PostFormValue("id") != "42" || r.PostFormValue("reason") == "" {
						t.Error("invalid cancellation")
					}
					fmt.Fprint(w, `{"status":200,"msg":"请求成功"}`)
				case "/host/header":
					if r.Method != "GET" || r.URL.Query().Get("host_id") != "42" {
						t.Error("bad lookup")
					}
					fmt.Fprint(w, `{"status":200,"data":{"host_data":{"id":42,"status":"Paid","domainstatus":"Active"},"host_cancel":{"type":"Immediate"}}}`)
				default:
					t.Errorf("unexpected request %s", r.URL)
				}
			})
			a.core.cfg.CancelType = kind
			ctx := t.Context()
			receipt, err := a.Destroy(ctx, &p.DestroyRequest{InstanceId: 42})
			if err != nil || !receipt.GetOk() || receipt.GetTaskStatus() != "pending" || receipt.GetTaskId() == "" || receipt.Deleted {
				t.Fatalf("premature delete: %v %v", receipt, err)
			}
			got, err := a.QueryTask(ctx, &p.QueryTaskRequest{InstanceId: 42, TaskId: receipt.TaskId})
			if err != nil || got.Deleted || got.TaskStatus != "pending" || got.Action != "delete" || got.HostId != 42 || cancels != 1 {
				t.Fatalf("pending: %v %v, writes %d", got, err, cancels)
			}
			if _, err = a.QueryTask(ctx, &p.QueryTaskRequest{InstanceId: 43, TaskId: receipt.TaskId}); err == nil {
				t.Error("wrong instance accepted")
			}
		})
	}
}

func TestFinance358CancelConfirmation(t *testing.T) {
	for _, test := range []struct {
		state   string
		deleted bool
	}{{"Deleted", true}, {"Terminated", true}, {"Pending", false}, {"Cancelled", false}, {"Failed", false}, {"missing", false}, {"other", false}} {
		t.Run(test.state, func(t *testing.T) {
			a := financeServer(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "GET" || r.URL.Path != "/host/header" {
					t.Errorf("unexpected request %s", r.URL)
				}
				switch test.state {
				case "missing":
					fmt.Fprint(w, `{"status":406}`)
				case "other":
					fmt.Fprint(w, `{"status":200,"data":{"host_data":{"id":41,"domainstatus":"Deleted"}}}`)
				default:
					fmt.Fprintf(w, `{"status":200,"data":{"host_data":{"id":42,"domainstatus":%q}}}`, test.state)
				}
			})
			got, err := a.QueryTask(t.Context(), &p.QueryTaskRequest{InstanceId: 42, TaskId: "zjmf-cancel:42"})
			if test.state == "missing" || test.state == "other" {
				if err == nil {
					t.Errorf("expected lookup failure: %v", got)
				}
				return
			}
			if err != nil || got.Deleted != test.deleted || (got.TaskStatus == "succeeded") != test.deleted || got.HostId != 42 {
				t.Fatal(got, err)
			}
		})
	}
}

func TestFinanceInvoiceEvidence(t *testing.T) {
	// A successful envelope must never override an explicitly unpaid invoice.
	for _, tc := range []struct {
		name, reply string
		ok          bool
	}{
		{"unpaid scalar", `{"status":1001,"data":{"invoice":"Unpaid"}}`, false},
		{"unpaid payload", `{"status":1001,"data":{"status":"Unpaid"}}`, false},
		{"unpaid flag", `{"status":1001,"data":{"invoice":{"paid":false}}}`, false},
		{"mismatched fields", `{"status":1001,"data":{"invoice":{"id":73,"invoice_id":74,"status":"Paid"}}}`, false},
		{"unpaid", `{"status":1001,"data":{"invoices":{"status":"Unpaid"}}}`, false},
		{"payment failed", `{"status":1001,"data":{"paid":false}}`, false},
		{"wrong invoice", `{"status":1001,"data":{"invoice":{"id":74,"status":"Paid"}}}`, false},
		{"ambiguous invoices", `{"status":1001,"data":{"invoices":[{"id":73,"status":"Paid"},{"id":74,"status":"Paid"}]}}`, false},
		{"matching paid invoice", `{"status":200,"data":{"invoices":[{"id":73,"status":"Paid"}]}}`, true},
		{"paid flag conflicts", `{"status":200,"data":{"paid":true,"invoice":{"status":"Cancelled"}}}`, false},
		{"no invoice status", `{"status":200,"data":{"invoiceid":73}}`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			a := financeServer(t, func(w http.ResponseWriter, r *http.Request) {
				calls++
				if r.URL.Path != "/apply_credit" || r.PostFormValue("invoiceid") != "73" {
					t.Error("incorrect invoice request")
				}
				fmt.Fprint(w, tc.reply)
			})
			c, _ := a.core.newClient()
			_, err := c.pay(t.Context(), fields{"status": 200, "data": fields{"invoiceid": 73}}, false)
			if (err == nil) != tc.ok || calls != 1 {
				t.Fatalf("calls=%d, error=%v", calls, err)
			}
		})
	}
}

func TestFinanceSettledOrderDoesNotDebitAgain(t *testing.T) {
	for _, test := range []struct {
		name         string
		status       int
		invoiceState string
		ok           bool
	}{
		{"already settled", 200, "Paid", true},
		{"conflicting response", 1001, "Unpaid", false},
	} {
		t.Run(test.name, func(t *testing.T) {
			a := financeServer(t, func(w http.ResponseWriter, r *http.Request) {
				t.Error("unexpected second payment", r.URL.Path)
				w.WriteHeader(400)
			})
			c, _ := a.core.newClient()
			_, err := c.pay(t.Context(), fields{"status": test.status, "data": fields{"invoiceid": 73, "invoice": fields{"id": 73, "status": test.invoiceState}}}, false)
			if (err == nil) != test.ok {
				t.Fatal(err)
			}
		})
	}
}

func TestFinanceHeaderWithoutID(t *testing.T) {
	for _, v := range []string{"matched", "wrong pid", "wrong order", "duplicate", "explicit mismatch", "foreign host"} {
		t.Run(v, func(t *testing.T) {
			a := financeServer(t, func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/host/header":
					key := ""
					if v == "explicit mismatch" {
						key = `"id":42,`
					}
					fmt.Fprintf(w, `{"status":200,"data":{"host_data":{%s"productid":35,"domain":"test-vm","orderid":10,"domainstatus":"Pending","dedicatedip":"2001:db8::8","port":"10022"}}}`, key)
				case "/host/list":
					if v == "explicit mismatch" {
						t.Error("must not replace explicit wrong id")
					}
					id, pid, order := 99, 35, 10
					switch v {
					case "foreign host":
						id = 42
					case "wrong pid":
						pid = 36
					case "wrong order":
						order = 11
					}
					extra := ""
					if v == "duplicate" {
						extra = `,{"id":42,"pid":35,"domain":"test-vm","orderid":10}`
					}
					fmt.Fprintf(w, `{"status":200,"data":{"list":[{"id":%d,"domain":"test-vm","orderid":%d,"pid":%d}%s]}}`, id, order, pid, extra)
				default:
					t.Errorf("unexpected %s", r.URL.Path)
				}
			})
			c, _ := a.core.newClient()
			h, e := c.financeHost(t.Context(), 99)
			if v == "matched" {
				if e != nil || h.HostID != 99 || h.RemoteIP != "[2001:db8::8]:10022" {
					t.Fatal("incorrect host or address", e)
				}
			} else if e == nil {
				t.Fatal("accepted ambiguous host")
			}
		})
	}
}
