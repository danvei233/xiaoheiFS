// Package zjmf358 implements a single-account, single-VM compatibility fixture.
// It never forwards requests, provisions resources, or persists credentials.
package zjmf358

import (
	"encoding/json"
	"mime"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

type object = map[string]any

type fixture struct {
	mu                        sync.Mutex
	credit, issued, paid      int
	cart, host, power, cancel string
	due                       time.Time
	cancelReads               int
}

// New starts with an empty cart and a fictional balance in cents.
func New(credit int) http.Handler {
	s := &fixture{credit: credit, issued: 98, paid: 98, due: time.Date(2099, 1, 1, 0, 0, 0, 0, time.UTC)}
	mux := http.NewServeMux()
	for _, path := range []string{"/cart/all", "/api/product/prodetail", "/cart/get_product_config", "/host/header", "/host/list"} {
		mux.HandleFunc("GET "+path, s.serve)
	}
	for _, path := range []string{"/zjmf_api_login", "/cart/clear", "/cart/add_to_shop", "/cart/settle", "/apply_credit", "/host/renew", "/host/cancel", "/provision/default", "/pay", "/check_order"} {
		mux.HandleFunc("POST "+path, s.serve)
	}
	return mux
}

func (s *fixture) serve(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/zjmf_api_login" && r.Header.Get("Authorization") != "Bearer fixture" {
		http.Error(w, "fixture authorization required", 401)
		return
	}
	args := r.URL.Query()
	if r.Method == "POST" {
		if typ, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); typ != "application/x-www-form-urlencoded" {
			http.Error(w, "form required", 415)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 32<<10)
		if err := r.ParseForm(); err != nil {
			http.Error(w, "invalid form", 400)
			return
		}
		args = r.PostForm
	}
	for _, values := range args {
		if len(values) != 1 {
			http.Error(w, "duplicate parameter", 400)
			return
		}
	}
	s.mu.Lock()
	reply := s.respond(r.URL.Path, args, r.URL.Query())
	s.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(reply)
}

func ok(data object) object { return object{"status": 200, "data": data} }
func invalid() object       { return object{"status": 406, "msg": "invalid fixture request or state"} }

func product() object {
	return object{"id": 81, "name": "Basic", "stock_control": 1, "qty": 1,
		"product_pricings": []object{{"currency": 3, "monthly": "10.50", "code": "CNY"}},
		"config_groups": []object{{"options": []object{
			{"id": 21, "option_type": 5, "sub": []object{{"id": 14, "option_name": "debian|Debian"}}},
			{"id": 22, "option_type": 6, "qty_minimum": 1},
			{"id": 23, "option_type": 8, "qty_minimum": 1, "unit": "GB"},
			{"id": 24, "option_type": 13, "qty_minimum": 40},
			{"id": 25, "option_type": 10, "qty_minimum": 10},
		}}},
	}
}

func (s *fixture) header() object {
	state := "Active"
	if s.cancel == "Immediate" && s.cancelReads >= 2 {
		state = "Deleted"
	}
	return object{"id": 42, "productid": 81, "domain": s.host, "invoice_id": 99, "domainstatus": state, "status": "Paid",
		"dedicatedip": "192.0.2.42", "billingcycle": "monthly", "nextduedate": s.due.Unix()}
}

func (s *fixture) respond(path string, f, q url.Values) object {
	switch path {
	case "/zjmf_api_login":
		if f.Get("username") == "agent" && f.Get("password") == "sample+&~" {
			return object{"status": 200, "jwt": "fixture"}
		}
		return object{"status": 400}
	case "/cart/all":
		group := object{"id": 8, "name": "Fixture", "products": []object{{"id": 81, "name": "Basic", "type": "hosting"}}}
		return ok(object{"products": []object{group}, "currency": "CNY", "count": 1})
	case "/api/product/prodetail":
		if f.Get("pids[0]") == "81" || f.Get("pids") == "81" {
			return ok(object{"detail": object{"81": product()}})
		}
	case "/cart/get_product_config":
		if f.Get("pid") == "81" {
			p := product()
			return ok(object{"products": object{"id": 81, "name": "Basic", "stock_control": 1, "qty": 1}, "config_groups": p["config_groups"], "product_pricings": p["product_pricings"]})
		}
	case "/cart/clear":
		s.cart = ""
		return object{"status": 200}
	case "/cart/add_to_shop":
		if s.host != "" || s.cart != "" || f.Get("host") == "" || f.Get("pid") != "81" || f.Get("currencyid") != "3" || f.Get("qty") != "1" ||
			f.Get("billingcycle") != "monthly" || f.Get("configoption[21]") != "14" || f.Get("os[id]") != "14" || f.Get("checkout") != "0" {
			return invalid()
		}
		s.cart = f.Get("host")
		// With checkout=0 the standard response omits the cart index.
		return object{"status": 200}
	case "/cart/settle":
		if s.cart == "" || f.Get("pos[0]") != "0" || f.Get("checkout") != "1" {
			return invalid()
		}
		s.host, s.cart = s.cart, ""
		s.issued++
		return ok(object{"invoiceid": s.issued})
	case "/host/renew":
		if s.paid >= 99 && s.cancel == "" && s.issued == s.paid && f.Get("hostid") == "42" && f.Get("billingcycles") == "monthly" {
			s.issued++
			return ok(object{"invoiceid": s.issued, "payment": "fixture"})
		}
	case "/apply_credit", "/pay":
		if path == "/pay" {
			if q.Get("action") != "billing" || q.Get("pay") != "true" || f.Get("payment") != "fixture" || f.Get("use_credit_limit") != "0" {
				return invalid()
			}
		} else if f.Get("enough") != "1" {
			return invalid()
		}
		if f.Get("invoiceid") != strconv.Itoa(s.issued) || f.Get("use_credit") != "1" || s.paid == s.issued || s.credit < 1050 {
			return object{"status": 400}
		}
		s.credit -= 1050
		s.paid = s.issued
		ids := []int{}
		if s.paid == 99 {
			s.power = "on"
			ids = append(ids, 42)
		} else {
			s.due = s.due.AddDate(0, 1, 0)
		}
		return object{"status": 1001, "data": object{"hostid": ids, "url": ""}}
	case "/check_order":
		id, err := strconv.Atoi(f.Get("id"))
		if err != nil || id < 99 || id > s.issued {
			return object{"status": 400}
		}
		if id <= s.paid {
			return object{"status": 1000, "msg": "支付成功", "data": ""}
		}
		return object{"status": 1001, "msg": "支付失败"}
	case "/host/list":
		rows := []object{}
		if s.paid >= 99 && strings.Contains(s.host, f.Get("search")) {
			rows = append(rows, s.header())
		}
		count := len(rows)
		if f.Get("page") != "" && f.Get("page") != "1" {
			rows = []object{}
		}
		return ok(object{"list": rows, "sum": count, "page": 1, "limit": 200})
	case "/host/header":
		if s.paid >= 99 && f.Get("host_id") == "42" {
			data := object{"host_cancel": []object{}}
			if s.cancel != "" {
				s.cancelReads++
				data["host_cancel"] = object{"type": s.cancel}
			}
			data["host_data"] = s.header()
			return ok(data)
		}
	case "/host/cancel":
		kind := f.Get("type")
		if s.paid >= 99 && s.cancel == "" && f.Get("id") == "42" && f.Get("reason") != "" && (kind == "Immediate" || kind == "Endofbilling") {
			s.cancel = kind
			return object{"status": 200}
		}
	case "/provision/default":
		if s.paid < 99 || f.Get("id") != "42" || s.cancel != "" {
			return invalid()
		}
		switch f.Get("func") {
		case "status":
			return ok(object{"status": s.power})
		case "on", "reboot":
			s.power = "on"
		case "off":
			s.power = "off"
		case "vnc":
			return ok(object{"url": "https://console.example.invalid/vnc"})
		case "crack_pass":
			if f.Get("password") == "" {
				return invalid()
			}
		case "reinstall":
			if f.Get("os") != "14" {
				return invalid()
			}
		default:
			return invalid()
		}
		return object{"status": 200}
	}
	return invalid()
}
