package main

import "testing"

func TestOptionalNodeScope(t *testing.T) {
	m, e := parseNodes("4=7,9;5=8")
	if e != nil || len(m[4]) != 2 || m[5][0] != 8 {
		t.Fatal(m, e)
	}
	for _, s := range []string{"4=", "4=0", "4=7,7", "4=7;4=9", "5", "=4"} {
		if _, e := parseNodes(s); e == nil {
			t.Fatal(s)
		}
	}
	store := func(n int) object { return object{"node_id": n, "store_id": 0, "status": 1} }
	data := object{"area": []any{object{"id": 4, "store": []any{store(7), store(9)}}}}
	img := object{"info": []any{store(7)}}
	def, _ := imageFilter(data, 4, nil)
	if !def(img) || !def(object{}) {
		t.Fatal("legacy")
	}
	only, e := imageFilter(data, 4, []int64{9})
	if e != nil || only(img) || only(object{}) {
		t.Fatal("node leak")
	}
	both, e := imageFilter(data, 4, m[4])
	if e != nil || both(img) {
		t.Fatal("partial match")
	}
	img["info"] = []any{store(7), store(9)}
	if !both(img) {
		t.Fatal("shared")
	}
	if _, e := imageFilter(data, 4, m[5]); e == nil {
		t.Fatal("other area")
	}
}
