package usecase

import (
	"context"
	"fmt"

	"go.uber.org/zap"

	"github.com/google/uuid"

	"github.com/97vaibhav/go-betting-app/internal/betting/domain"
	apperr "github.com/97vaibhav/go-betting-app/pkg/errors"
)

type BettingUseCase struct {
	betRepo       domain.BetRepository
	oddsGateway   domain.OddsGateway
	walletGateway domain.WalletGateway
	log           *zap.Logger
}

func NewBettingUseCase(r domain.BetRepository, o domain.OddsGateway, w domain.WalletGateway, log *zap.Logger) *BettingUseCase {
	return &BettingUseCase{
		betRepo:       r,
		oddsGateway:   o,
		walletGateway: w,
		log:           log.Named("betting.usecase"),
	}
}

type PlaceBetParams struct {
	UserID          string
	BetType         domain.BetType
	TotalStakeCents int64
	IdempotencyKey  string
	Legs            []PlaceBetLegParam
}

type PlaceBetLegParam struct {
	SelectionID string
	EventID     string
	MarketType  string
	StakeCents  int64
}

func (uc *BettingUseCase) PlaceBet(ctx context.Context, p PlaceBetParams) (*domain.BetSlip, error) {
	const op = "usecase.PlaceBet"

	// 1. Validate Idempotency
	if p.IdempotencyKey != "" {
		used, slip, err := uc.betRepo.IsIdempotencyKeyUsed(ctx, p.IdempotencyKey)
		if err != nil {
			return nil, apperr.Internal(op, err)
		}
		if used {
			return slip, nil // Return the already created slip
		}
	}

	// 2. Validate Request
	if p.TotalStakeCents <= 0 {
		return nil, apperr.Validation(op, "total_stake_cents must be positive")
	}
	if len(p.Legs) == 0 {
		return nil, apperr.Validation(op, "at least one leg is required")
	}
	if p.BetType == domain.BetTypeAccumulator && len(p.Legs) < 2 {
		return nil, apperr.Validation(op, "accumulator bets require at least 2 legs")
	}

	slipID := uuid.New().String()

	// 3. Verify Selections via Odds Gateway
	var domainLegs []domain.BetLeg
	var combinedOdds float64 = 1.0

	for _, lp := range p.Legs {
		selInfo, err := uc.oddsGateway.VerifySelection(ctx, lp.SelectionID, lp.EventID)
		if err != nil {
			return nil, err // Returns NotFound if selection doesn't exist
		}

		if selInfo.MarketStatus != "MARKET_STATUS_OPEN" {
			return nil, apperr.Validation(op, fmt.Sprintf("market for selection %s is not open", lp.SelectionID))
		}

		leg := domain.BetLeg{
			ID:              uuid.New().String(),
			SlipID:          slipID,
			SelectionID:     lp.SelectionID,
			EventID:         lp.EventID,
			MarketType:      lp.MarketType,
			SelectionName:   selInfo.Name,
			OddsAtPlacement: selInfo.OddsDecimal,
			StakeCents:      lp.StakeCents,
			Result:          domain.LegResultPending,
		}
		domainLegs = append(domainLegs, leg)

		if p.BetType == domain.BetTypeAccumulator {
			combinedOdds *= selInfo.OddsDecimal
		}
	}

	// 4. Calculate Payout
	var potentialPayout int64
	if p.BetType == domain.BetTypeAccumulator {
		potentialPayout = int64(float64(p.TotalStakeCents) * combinedOdds)
	} else {
		// Single bets
		for _, leg := range domainLegs {
			potentialPayout += int64(float64(leg.StakeCents) * leg.OddsAtPlacement)
		}
	}

	// 5. Reserve Funds via Wallet Gateway
	refID := fmt.Sprintf("bet_%s", slipID)
	err := uc.walletGateway.ReserveFunds(ctx, p.UserID, p.TotalStakeCents, refID, "Bet Reservation")
	if err != nil {
		return nil, err // Insufficient funds or error
	}

	// 6. Persist BetSlip
	var idemKeyPtr *string
	if p.IdempotencyKey != "" {
		idemKeyPtr = &p.IdempotencyKey
	}

	slip := &domain.BetSlip{
		ID:                   slipID,
		UserID:               p.UserID,
		BetType:              p.BetType,
		TotalStakeCents:      p.TotalStakeCents,
		PotentialPayoutCents: potentialPayout,
		Status:               domain.BetStatusPending,
		IdempotencyKey:       idemKeyPtr,
		Legs:                 domainLegs,
	}

	if err := uc.betRepo.PlaceBet(ctx, slip); err != nil {
		// ROLLBACK
		uc.log.Warn("failed to persist bet slip, performing rollback", zap.String("slip_id", slipID))
		rbErr := uc.walletGateway.CreditFunds(ctx, p.UserID, p.TotalStakeCents, refID+"_rollback", "Bet Placement Rollback")
		if rbErr != nil {
			uc.log.Error("CRITICAL: Failed to rollback wallet after bet persist failure!", zap.String("slip_id", slipID), zap.Error(rbErr))
			// Ideally this creates an alert or queues a retry in a background job
		}
		return nil, err
	}

	return slip, nil
}

func (uc *BettingUseCase) GetBet(ctx context.Context, slipID string) (*domain.BetSlip, error) {
	if slipID == "" {
		return nil, apperr.Validation("usecase.GetBet", "slip_id is required")
	}
	return uc.betRepo.GetBetByID(ctx, slipID)
}

func (uc *BettingUseCase) GetBetHistory(ctx context.Context, userID string, status *domain.BetStatus, limit int, pageToken string) ([]domain.BetSlip, string, error) {
	if userID == "" {
		return nil, "", apperr.Validation("usecase.GetBetHistory", "user_id is required")
	}
	
	if limit <= 0 {
		limit = 20
	} else if limit > 100 {
		limit = 100
	}
	
	// We'll pass the page token straight to repository for simplicity
	return uc.betRepo.GetBetHistory(ctx, userID, status, limit, pageToken)
}
