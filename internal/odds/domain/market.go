package domain

import "time"

type MarketStatus int

const (
	MarketStatusUnspecified MarketStatus = iota
	MarketStatusOpen
	MarketStatusSuspended
	MarketStatusClosed
)

type Market struct {
	ID            string       `gorm:"column:market_id;type:uuid;primaryKey"`
	EventID       string       `gorm:"column:event_id;type:uuid;not null"`
	MarketType    string       `gorm:"column:market_type;type:varchar(50);not null"`
	Status        MarketStatus `gorm:"column:status;type:smallint;not null;default:0"`
	SuspendReason string       `gorm:"column:suspend_reason;type:varchar(255);not null;default:''"`
	Selections    []Selection  `gorm:"foreignKey:MarketID;references:ID"`
	CreatedAt     time.Time    `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt     time.Time    `gorm:"column:updated_at;autoUpdateTime"`
}

func (Market) TableName() string {
	return "markets"
}
