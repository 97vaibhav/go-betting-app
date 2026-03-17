package domain

import "time"

type KYCStatus int

const (
	KYCStatusUnspecified KYCStatus = iota
	KYCStatusPending
	KYCStatusVerified
	KYCStatusRejected
)

type User struct {
	ID           string    `gorm:"column:user_id;type:uuid;primaryKey"`
	Email        string    `gorm:"column:email;type:varchar(255);uniqueIndex:idx_users_email;not null"`
	Mobile       string    `gorm:"column:mobile;type:varchar(20);uniqueIndex:idx_users_mobile;not null"`
	PasswordHash string    `gorm:"column:password_hash;type:varchar(255);not null"`
	FullName     string    `gorm:"column:full_name;type:varchar(255);not null"`
	DOB          time.Time `gorm:"column:dob;type:date;not null"`
	Country      string    `gorm:"column:country;type:varchar(3);not null"`
	Currency     string    `gorm:"column:currency;type:varchar(3);not null;default:'USD'"`
	KYCStatus    KYCStatus `gorm:"column:kyc_status;type:smallint;not null;default:0"`
	IsVerified   bool      `gorm:"column:is_verified;not null;default:false"`
	CreatedAt    time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt    time.Time `gorm:"column:updated_at;autoUpdateTime"`
}

func (User) TableName() string {
	return "users"
}
