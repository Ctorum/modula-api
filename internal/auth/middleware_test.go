package auth

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func TestReviewerRouteAccess(t *testing.T) {
	gin.SetMode(gin.TestMode)
	jwtSecret = []byte("test-secret-with-at-least-32-characters")
	original := lookupUser
	defer func() { lookupUser = original }()
	lookupUser = func(id string) (User, error) {
		roles := map[string]string{"plain": RoleUser, "boss": RoleReviewer}
		role, ok := roles[id]
		if !ok {
			return User{}, errors.New("not found")
		}
		u := User{Role: role}
		if id == "boss" {
			u.TokenVersion = 1
		}
		u.ID = id
		return u, nil
	}

	r := gin.New()
	r.GET("/review", RequireAuth(), RequireReviewer(), func(c *gin.Context) { c.Status(http.StatusOK) })

	versioned := func(id string, version int) string {
		token, err := GenerateToken(id, version)
		if err != nil {
			t.Fatal(err)
		}
		return "Bearer " + token
	}
	bearer := func(id string) string {
		if id == "boss" {
			return versioned(id, 1)
		}
		return versioned(id, 0)
	}
	expired, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Subject:   "boss",
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Hour)),
	}).SignedString(jwtSecret)
	unsigned, _ := jwt.NewWithClaims(jwt.SigningMethodNone, jwt.RegisteredClaims{Subject: "boss"}).SignedString(jwt.UnsafeAllowNoneSignatureType)

	cases := map[string]struct {
		header string
		want   int
	}{
		"no header":    {"", http.StatusUnauthorized},
		"garbage":      {"Bearer abc", http.StatusUnauthorized},
		"expired":      {"Bearer " + expired, http.StatusUnauthorized},
		"unsigned":     {"Bearer " + unsigned, http.StatusUnauthorized},
		"deleted user": {bearer("ghost"), http.StatusUnauthorized},
		"old password": {versioned("boss", 0), http.StatusUnauthorized},
		"plain user":   {bearer("plain"), http.StatusForbidden},
		"reviewer":     {bearer("boss"), http.StatusOK},
	}
	for name, tc := range cases {
		req := httptest.NewRequest(http.MethodGet, "/review", nil)
		if tc.header != "" {
			req.Header.Set("Authorization", tc.header)
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != tc.want {
			t.Errorf("%s: status %d, want %d", name, w.Code, tc.want)
		}
	}
}
