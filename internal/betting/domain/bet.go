package domain

import "time"

type BetType int

const (
	BetTypeUnspecified BetType = iota
	BetTypeSingle
	BetTypeAccumulator
)

type BetStatus int

const (
	BetStatusUnspecified BetStatus = iota
	BetStatusPending
	BetStatusActive
	BetStatusWon
	BetStatusLost
	BetStatusVoid
	BetStatusCashedOut
)

type LegResult int

const (
	LegResultUnspecified LegResult = iota
	LegResultPending
	LegResultWon
	LegResultLost
	LegResultVoid
)

type BetSlip struct {
	ID                   string     `gorm:"column:slip_id;type:uuid;primaryKey"`
	UserID               string     `gorm:"column:user_id;type:uuid;not null"`
	BetType              BetType    `gorm:"column:bet_type;type:smallint;not null;default:0"`
	TotalStakeCents      int64      `gorm:"column:total_stake_cents;type:bigint;not null"`
	PotentialPayoutCents int64      `gorm:"column:potential_payout_cents;type:bigint;not null"`
	Status               BetStatus  `gorm:"column:status;type:smallint;not null;default:0"`
	IdempotencyKey       *string    `gorm:"column:idempotency_key;type:varchar(255);unique"`
	Legs                 []BetLeg   `gorm:"foreignKey:SlipID;references:ID"`
	CreatedAt            time.Time  `gorm:"column:created_at;autoCreateTime"`
	SettledAt            *time.Time `gorm:"column:settled_at"`
}

func (BetSlip) TableName() string {
	return "bet_slips"
}

type BetLeg struct {
	ID              string    `gorm:"column:leg_id;type:uuid;primaryKey"`
	SlipID          string    `gorm:"column:slip_id;type:uuid;not null"`
	SelectionID     string    `gorm:"column:selection_id;type:uuid;not null"`
	EventID         string    `gorm:"column:event_id;type:uuid;not null"`
	MarketType      string    `gorm:"column:market_type;type:varchar(50);not null"`
	SelectionName   string    `gorm:"column:selection_name;type:varchar(255);not null"`
	OddsAtPlacement float64   `gorm:"column:odds_at_placement;type:numeric(10,4);not null"`
	StakeCents      int64     `gorm:"column:stake_cents;type:bigint;not null"`
	Result          LegResult `gorm:"column:result;type:smallint;not null;default:0"`
	CreatedAt       time.Time `gorm:"column:created_at;autoCreateTime"`
}

func (BetLeg) TableName() string {
	return "bet_legs"
}
