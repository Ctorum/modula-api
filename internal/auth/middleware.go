package auth

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"modula-api/internal/infra"
)

const (
	CtxUserID = "user_id"
	CtxRole   = "role"
)

var lookupUser = func(userID string) (User, error) {
	var u User
	err := infra.DB.First(&u, "id = ?", userID).Error
	return u, err
}

func RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		scheme, token, found := strings.Cut(c.GetHeader("Authorization"), " ")
		if !found || !strings.EqualFold(scheme, "Bearer") || token == "" {
			abort(c, http.StatusUnauthorized, "Authentication required")
			return
		}
		claims, err := ParseToken(token)
		if err != nil {
			abort(c, http.StatusUnauthorized, "Invalid or expired token")
			return
		}
		user, err := lookupUser(claims.Subject)
		if err != nil || user.TokenVersion != claims.Version {
			abort(c, http.StatusUnauthorized, "Invalid or expired token")
			return
		}
		c.Set(CtxUserID, user.ID)
		c.Set(CtxRole, user.Role)
		c.Next()
	}
}

func RequireReviewer() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.GetString(CtxRole) != RoleReviewer {
			abort(c, http.StatusForbidden, "Reviewer role required")
			return
		}
		c.Next()
	}
}

func abort(c *gin.Context, status int, message string) {
	infra.Fail(c, status, message, nil)
	c.Abort()
}
