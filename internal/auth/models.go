package auth

import "modula-api/internal/infra"

const (
	RoleUser     = "user"
	RoleReviewer = "reviewer"
)

type User struct {
	infra.TypeIDMixin
	Email        string `json:"email" gorm:"uniqueIndex;not null"`
	PasswordHash string `json:"-" gorm:"not null"`
	Role         string `json:"role" gorm:"not null;default:'user';check:chk_users_role,role IN ('user','reviewer')"`
	infra.TimestampMixin
}

func (User) TableName() string { return "users" }

func PromoteReviewers(emails []string) error {
	if len(emails) == 0 {
		return nil
	}
	return infra.DB.Model(&User{}).Where("email IN ?", emails).Update("role", RoleReviewer).Error
}
