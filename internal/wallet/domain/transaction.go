package domain

import "time"

type TransactionType int

const (
	TransactionTypeUnspecified TransactionType = iota
	TransactionTypeCredit
	TransactionTypeDebit
)

func (t TransactionType) String() string {
	switch t {
	case TransactionTypeCredit:
		return "credit"
	case TransactionTypeDebit:
		return "debit"
	default:
		return "unspecified"
	}
}

type ReferenceType int

const (
	ReferenceTypeUnspecified ReferenceType = iota
	ReferenceTypeBet
	ReferenceTypeDeposit
	ReferenceTypeWithdrawal
	ReferenceTypePayout
)

func (t ReferenceType) String() string {
	switch t {
	case ReferenceTypeBet:
		return "bet"
	case ReferenceTypeDeposit:
		return "deposit"
	case ReferenceTypeWithdrawal:
		return "withdrawal"
	case ReferenceTypePayout:
		return "payout"
	default:
		return "unspecified"
	}
}

type WalletTransaction struct {
	ID               string          `gorm:"column:tx_id;type:uuid;primaryKey"`
	WalletID         string          `gorm:"column:wallet_id;type:uuid;not null;index:idx_wallet_tx_wallet_id"`
	Type             TransactionType `gorm:"column:type;type:smallint;not null"`
	AmountCents      int64           `gorm:"column:amount_cents;type:bigint;not null"`
	BalanceAfterCents int64          `gorm:"column:balance_after_cents;type:bigint;not null"`
	ReferenceID      string          `gorm:"column:reference_id;type:varchar(255);not null;index:idx_wallet_tx_reference_id"`
	ReferenceType    ReferenceType   `gorm:"column:reference_type;type:smallint;not null;default:0"`
	Description      string          `gorm:"column:description;type:text;not null;default:''"`
	CreatedAt        time.Time       `gorm:"column:created_at;autoCreateTime"`
}

func (WalletTransaction) TableName() string {
	return "wallet_transactions"
}

