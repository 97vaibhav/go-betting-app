package domain

import "time"

type Wallet struct {
	ID               string    `gorm:"column:wallet_id;type:uuid;primaryKey"`
	UserID           string    `gorm:"column:user_id;type:uuid;uniqueIndex:idx_wallets_user_id;not null"`
	Currency         string    `gorm:"column:currency;type:varchar(3);not null;default:'USD'"`
	RealBalanceCents int64     `gorm:"column:real_balance_cents;type:bigint;not null;default:0"`
	BonusBalanceCents int64    `gorm:"column:bonus_balance_cents;type:bigint;not null;default:0"`
	Version          int       `gorm:"column:version;type:integer;not null;default:1"`
	CreatedAt        time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt        time.Time `gorm:"column:updated_at;autoUpdateTime"`
}

func (Wallet) TableName() string {
	return "wallets"
}

