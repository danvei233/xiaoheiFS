package provider

import (
	"encoding/json"
	"testing"
)

func TestProfile(t *testing.T) {
	var r Registry
	d := Field{Key: "system_disk_size", Name: "系统盘", Type: "integer", Change: "increase_only", Default: float64(30)}
	if err := r.Put(d); err != nil {
		t.Fatal(err)
	}
	a := r.Snapshot()
	r.Remove(d.Key)
	if len(r.Snapshot().Fields) != 0 || len(a.Fields) != 1 {
		t.Fatal("registry")
	}
	for _, v := range []any{float64(3), 1.5, "30", false} {
		if a.Validate(Values{d.Key: v}, nil) == nil && v != float64(3) {
			t.Fatal(v)
		}
	}
	if a.Check(nil, Values{d.Key: float64(20)}, false) == nil {
		t.Fatal("shrink")
	}
	if a.Check(nil, Values{d.Key: float64(40)}, false) != nil {
		t.Fatal("grow")
	}
	if a.Validate(Values{"old": true}, Values{"old": true}) != nil || a.Validate(Values{"old": true}, nil) == nil {
		t.Fatal("retired")
	}
	b, _ := json.Marshal(a.Resolve(Values{"old": true}))
	if string(b) != "{\"system_disk_size\":30}" {
		t.Fatal(string(b))
	}
}
func TestChanges(t *testing.T) {
	for _, c := range []string{"fixed", "increase_only", "decrease_only", "free"} {
		s := Schema{Fields: []Field{{Key: "n", Type: "integer", Name: "数量", Change: c}}}
		for _, n := range []float64{1, 2, 3} {
			ok := n == 2 || c == "free" || c == "increase_only" && n > 2 || c == "decrease_only" && n < 2
			if (s.Check(Values{"n": float64(2)}, Values{"n": n}, false) == nil) != ok {
				t.Fatal(c, n)
			}
		}
	}
}
