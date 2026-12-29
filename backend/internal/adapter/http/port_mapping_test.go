package http

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestPortMappingPayload(t *testing.T) {
	for _, tc := range []struct {
		body     string
		want     int64
		external string
	}{
		{`{"dport":8080}`, 8080, ""},
		{`{"dport":53,"protocol":"udp"}`, 53, ""},
		{`{"dport":53,"protocol":"tcp+udp"}`, 53, ""},
		{`{"dport":53,"protocol":"tcp"}`, 53, ""},
		{`{"dport":53,"protocol":"all"}`, 0, ""},
		{`{"dport":53,"protocol":3}`, 0, ""},
		{`{"dport":" 22 ","sport":""}`, 22, ""},
		{`{"dport":1,"sport":65535}`, 1, "65535"},
		{`{"dport":"65535","sport":" 20001 "}`, 65535, "20001"},
		{`{"dport":22,"sport":null}`, 22, ""},
		{`{}`, 0, ""},
		{`{"dport":0}`, 0, ""},
		{`{"dport":65536}`, 0, ""},
		{`{"dport":8080.5}`, 0, ""},
		{`{"dport":"22.5"}`, 0, ""},
		{`{"dport":22,"sport":"0"}`, 0, ""},
		{`{"dport":22,"sport":-1}`, 0, ""},
		{`{"dport":22,"sport":"65536"}`, 0, ""},
		{`{"dport":22,"sport":3.2}`, 0, ""},
	} {
		t.Run(tc.body, func(t *testing.T) {
			c, _ := gin.CreateTestContext(httptest.NewRecorder())
			c.Request = httptest.NewRequest("POST", "/", strings.NewReader(tc.body))
			var req portMappingPayload
			err := bindJSON(c, &req)
			if tc.want == 0 {
				if err == nil {
					t.Fatal("accepted invalid port")
				}
				return
			}
			if err != nil || int64(req.Dport) != tc.want || req.Sport.String() != tc.external || req.Name != "" {
				t.Fatalf("mapping %+v, err %v", req, err)
			}
		})
	}
}
