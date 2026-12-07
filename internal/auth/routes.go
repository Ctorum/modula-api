package auth

import (
	"errors"
	"math"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"modula-api/internal/infra"
)

func AuthRoutes(r *gin.RouterGroup) {
	r.POST("/register", RegisterService)
	r.POST("/login", LoginService)
	r.GET("/me", RequireAuth(), MeService)
	r.PATCH("/me", RequireAuth(), UpdateProfileService)
	r.PUT("/password", RequireAuth(), ChangePasswordService)
}

func RegisterService(c *gin.Context) {
	var in CredentialsInput
	if err := c.ShouldBindJSON(&in); err != nil {
		infra.BadRequest(c, err)
		return
	}
	in.Normalize()
	if err := in.ValidateRegistration(); err != nil {
		infra.BadRequest(c, err)
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		infra.Fail(c, http.StatusInternalServerError, "Failed to process password", err)
		return
	}
	user := User{
		TypeIDMixin:  infra.TypeIDMixin{ID: infra.NewID(infra.PrefixUser)},
		Email:        in.Email,
		PasswordHash: string(hash),
		Role:         RoleUser,
	}
	err = infra.DB.Create(&user).Error
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		infra.Fail(c, http.StatusConflict, "Email already registered", nil)
		return
	}
	if err != nil {
		infra.Fail(c, http.StatusInternalServerError, "Failed to create user", err)
		return
	}
	respondWithToken(c, http.StatusCreated, "Registered successfully", user)
}

func LoginService(c *gin.Context) {
	var in CredentialsInput
	if err := c.ShouldBindJSON(&in); err != nil {
		infra.BadRequest(c, err)
		return
	}
	in.Normalize()

	ip := c.ClientIP()
	if !allowAttempt(c, ip, in.Email) {
		return
	}

	var user User
	if err := infra.DB.First(&user, "email = ?", in.Email).Error; err != nil {
		infra.Fail(c, http.StatusUnauthorized, "Invalid credentials", nil)
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(in.Password)) != nil {
		infra.Fail(c, http.StatusUnauthorized, "Invalid credentials", nil)
		return
	}
	limiter.succeed(ip, in.Email)
	respondWithToken(c, http.StatusOK, "Logged in successfully", user)
}

func MeService(c *gin.Context) {
	user, err := lookupUser(c.GetString(CtxUserID))
	if err != nil {
		infra.Fail(c, http.StatusInternalServerError, "Failed to retrieve user", err)
		return
	}
	infra.OK(c, http.StatusOK, "User retrieved successfully", toUserOut(user))
}

func UpdateProfileService(c *gin.Context) {
	var in ProfileInput
	if err := c.ShouldBindJSON(&in); err != nil {
		infra.BadRequest(c, err)
		return
	}
	if err := in.Validate(); err != nil {
		infra.BadRequest(c, err)
		return
	}
	user, err := lookupUser(c.GetString(CtxUserID))
	if err == nil {
		err = infra.DB.Model(&user).Update("name", *in.Name).Error
	}
	if err != nil {
		infra.Fail(c, http.StatusInternalServerError, "Failed to update profile", err)
		return
	}
	infra.OK(c, http.StatusOK, "Profile updated successfully", toUserOut(user))
}

func ChangePasswordService(c *gin.Context) {
	var in PasswordInput
	if err := c.ShouldBindJSON(&in); err != nil {
		infra.BadRequest(c, err)
		return
	}
	if err := validatePassword(in.NewPassword); err != nil {
		infra.BadRequest(c, err)
		return
	}
	user, err := lookupUser(c.GetString(CtxUserID))
	if err != nil {
		infra.Fail(c, http.StatusInternalServerError, "Failed to change password", err)
		return
	}
	ip := c.ClientIP()
	if !allowAttempt(c, ip, user.Email) {
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(in.CurrentPassword)) != nil {
		infra.Fail(c, http.StatusForbidden, "Current password is incorrect", nil)
		return
	}
	limiter.succeed(ip, user.Email)
	hash, err := bcrypt.GenerateFromPassword([]byte(in.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		infra.Fail(c, http.StatusInternalServerError, "Failed to process password", err)
		return
	}
	user.PasswordHash = string(hash)
	user.TokenVersion++
	if err := infra.DB.Model(&user).Select("password_hash", "token_version").Updates(&user).Error; err != nil {
		infra.Fail(c, http.StatusInternalServerError, "Failed to change password", err)
		return
	}
	respondWithToken(c, http.StatusOK, "Password changed successfully", user)
}

func allowAttempt(c *gin.Context, ip, email string) bool {
	wait, ok := limiter.reserve(ip, email)
	if !ok {
		c.Header("Retry-After", strconv.Itoa(int(math.Ceil(wait.Seconds()))))
		infra.Fail(c, http.StatusTooManyRequests, "Too many login attempts, try again later", nil)
	}
	return ok
}

func respondWithToken(c *gin.Context, status int, message string, user User) {
	token, err := GenerateToken(user.ID, user.TokenVersion)
	if err != nil {
		infra.Fail(c, http.StatusInternalServerError, "Failed to generate token", err)
		return
	}
	infra.OK(c, status, message, AuthOut{Token: token, User: toUserOut(user)})
}
