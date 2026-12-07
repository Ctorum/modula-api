package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func TestCORSConfig(t *testing.T) {
	gin.SetMode(gin.TestMode)
	t.Setenv("CORS_ORIGIN", " http://localhost:3000 , , http://10.1.14.*:3000 ")

	r := gin.New()
	r.Use(cors.New(corsConfig()))
	r.GET("/voicings", func(c *gin.Context) { c.Status(http.StatusOK) })

	cases := []struct {
		origin string
		want   int
	}{
		{"http://localhost:3000", http.StatusOK},
		{"http://10.1.14.172:3000", http.StatusOK},
		{"http://10.1.15.1:3000", http.StatusForbidden},
		{"http://evil.example:3000", http.StatusForbidden},
		{"", http.StatusOK},
	}
	for _, tc := range cases {
		req := httptest.NewRequest(http.MethodGet, "/voicings", nil)
		if tc.origin != "" {
			req.Header.Set("Origin", tc.origin)
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != tc.want {
			t.Errorf("origin %q: status %d, want %d", tc.origin, w.Code, tc.want)
		}
	}

	req := httptest.NewRequest(http.MethodOptions, "/voicings", nil)
	req.Header.Set("Origin", "http://localhost:3000")
	req.Header.Set("Access-Control-Request-Method", "GET")
	req.Header.Set("Access-Control-Request-Headers", "authorization")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if allowed := w.Header().Get("Access-Control-Allow-Headers"); !strings.Contains(strings.ToLower(allowed), "authorization") {
		t.Fatalf("Access-Control-Allow-Headers = %q, must include authorization", allowed)
	}
	if methods := w.Header().Get("Access-Control-Allow-Methods"); !strings.Contains(methods, http.MethodPatch) {
		t.Fatalf("Access-Control-Allow-Methods = %q, must include PATCH", methods)
	}
}
