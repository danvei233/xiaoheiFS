package http

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func TestRefreshLifetime(t *testing.T) {
	h := &Handler{jwtSecret: []byte("test-secret")}
	const day = 24 * time.Hour
	for _, role := range []string{"admin", "user"} {
		for _, tc := range []struct {
			name, ua            string
			age, lifetime, want time.Duration
		}{
			{"mobile", "Dart/3.8 (dart:io)", 90 * day, 120 * day, 120 * day},
			{"legacy", "Dart/3.6 (dart:io)", 6 * day, 7 * day, 120 * day},
			{"browser", "Mozilla/5.0 (Android)", 6 * day, 7 * day, 7 * day},
			{"unknown", "", day, 7 * day, 7 * day},
			{"expired", "Dart/3.8 (dart:io)", 121 * day, 120 * day, 0},
		} {
			t.Run(role+"/"+tc.name, func(t *testing.T) {
				issued := time.Now().Add(-tc.age)
				raw, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
					"user_id": 1, "role": role, "type": "refresh", "iat": issued.Unix(), "exp": issued.Add(tc.lifetime).Unix(), "mfa": 1,
				}).SignedString(h.jwtSecret)
				if err != nil {
					t.Fatal(err)
				}
				body, _ := json.Marshal(map[string]string{"refresh_token": raw})
				w := httptest.NewRecorder()
				c, _ := gin.CreateTestContext(w)
				c.Request = httptest.NewRequest("POST", "/", bytes.NewReader(body))
				c.Request.Header.Set("Content-Type", "application/json")
				c.Request.Header.Set("User-Agent", tc.ua)
				if role == "admin" {
					h.AdminRefresh(c)
				} else {
					h.Refresh(c)
				}
				if tc.want == 0 {
					if w.Code != 401 {
						t.Fatalf("expired status %d", w.Code)
					}
					return
				}
				if w.Code != 200 {
					t.Fatalf("refresh status %d", w.Code)
				}
				var result struct {
					Refresh string `json:"refresh_token"`
				}
				if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
					t.Fatal(err)
				}
				claims, err := h.parseRefreshToken(result.Refresh)
				if err != nil {
					t.Fatal(err)
				}
				exp, err := claims.GetExpirationTime()
				if err != nil || exp == nil {
					t.Fatal("missing expiration")
				}
				if delta := time.Until(exp.Time) - tc.want; delta < -2*time.Second || delta > time.Second {
					t.Errorf("remaining %v, want %v", time.Until(exp.Time), tc.want)
				}
				if role == "admin" && claims["mfa"] != float64(1) {
					t.Error("lost MFA")
				}
			})
		}
	}
}
