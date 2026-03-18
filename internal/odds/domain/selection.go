package domain

import "time"

type Selection struct {
	ID            string    `gorm:"column:selection_id;type:uuid;primaryKey"`
	MarketID      string    `gorm:"column:market_id;type:uuid;not null"`
	Name          string    `gorm:"column:name;type:varchar(255);not null"`
	OddsDecimal   float64   `gorm:"column:odds_decimal;type:numeric(10,4);not null"`
	OddsUpdatedAt time.Time `gorm:"column:odds_updated_at;type:timestamptz;not null;default:now()"`
	CreatedAt     time.Time `gorm:"column:created_at;autoCreateTime"`
}

func (Selection) TableName() string {
	return "selections"
}
