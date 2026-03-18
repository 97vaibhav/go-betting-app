package usecase

import (
	"context"
	"fmt"
	"time"

	"go.uber.org/zap"

	"github.com/google/uuid"

	"github.com/97vaibhav/go-betting-app/internal/betting/domain"
	"github.com/97vaibhav/go-betting-app/internal/betting/publisher"
	apperr "github.com/97vaibhav/go-betting-app/pkg/errors"
)

type BettingUseCase struct {
	betRepo       domain.BetRepository
	oddsGateway   domain.OddsGateway
	walletGateway domain.WalletGateway
	publisher     publisher.BetEventPublisher
	graders       domain.GraderRegistry
	log           *zap.Logger
}

func NewBettingUseCase(r domain.BetRepository, o domain.OddsGateway, w domain.WalletGateway, pub publisher.BetEventPublisher, graders domain.GraderRegistry, log *zap.Logger) *BettingUseCase {
	return &BettingUseCase{
		betRepo:       r,
		oddsGateway:   o,
		walletGateway: w,
		publisher:     pub,
		graders:       graders,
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

	// Publish bet.placed event (fire-and-forget, non-fatal if it fails)
	if pubErr := uc.publisher.PublishBetPlaced(ctx, slip); pubErr != nil {
		uc.log.Error("failed to publish bet.placed event", zap.String("slip_id", slipID), zap.Error(pubErr))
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

// SettleBets is triggered by a match.event from Kafka.
// It finds all pending legs for the event, grades them, and settles the parent slips.
func (uc *BettingUseCase) SettleBets(ctx context.Context, eventID string, homeScore, awayScore int32) error {
	const op = "usecase.SettleBets"

	legs, err := uc.betRepo.GetPendingLegsByEventID(ctx, eventID)
	if err != nil {
		return err
	}

	if len(legs) == 0 {
		uc.log.Info("no pending legs found for event", zap.String("event_id", eventID))
		return nil
	}

	// Group legs by SlipID so we can evaluate the parent slip later
	slipIDs := make(map[string]struct{})

	for _, leg := range legs {
		grader, ok := uc.graders[leg.MarketType]
		if !ok {
			uc.log.Error("no grader found for market type", zap.String("market_type", leg.MarketType))
			continue
		}

		result := grader.Grade(leg.SelectionName, homeScore, awayScore)
		if err := uc.betRepo.SettleLeg(ctx, leg.ID, result); err != nil {
			uc.log.Error("failed to settle leg", zap.String("leg_id", leg.ID), zap.Error(err))
			continue
		}
		
		slipIDs[leg.SlipID] = struct{}{}
	}

	// For each affected slip, evaluate if the whole slip is completed
	for slipID := range slipIDs {
		if err := uc.evaluateSlipSettlement(ctx, slipID); err != nil {
			uc.log.Error("failed to evaluate slip", zap.String("slip_id", slipID), zap.Error(err))
		}
	}

	return nil
}

// evaluateSlipSettlement checks if all legs of a slip are graded.
// If so, it updates the slip status, credits user if won, and publishes bet.settled.
func (uc *BettingUseCase) evaluateSlipSettlement(ctx context.Context, slipID string) error {
	slip, err := uc.betRepo.GetBetByID(ctx, slipID)
	if err != nil {
		return err
	}

	if slip.Status != domain.BetStatusPending && slip.Status != domain.BetStatusActive {
		return nil // Already settled
	}

	allSettled := true
	anyLost := false
	anyVoid := false

	for _, leg := range slip.Legs {
		if leg.Result == domain.LegResultPending {
			allSettled = false
			break
		}
		if leg.Result == domain.LegResultLost {
			anyLost = true
		}
		if leg.Result == domain.LegResultVoid {
			anyVoid = true
		}
	}

	// If single leg lost, the whole accumulator/single slip is lost immediately
	// Even if other legs are pending.
	finalStatus := domain.BetStatusUnspecified

	if anyLost {
		finalStatus = domain.BetStatusLost
	} else if allSettled {
		if anyVoid {
			finalStatus = domain.BetStatusVoid
		} else {
			finalStatus = domain.BetStatusWon
		}
	}

	if finalStatus == domain.BetStatusUnspecified {
		return nil // Still waiting on other legs
	}

	now := time.Now()
	if err := uc.betRepo.SettleSlip(ctx, slipID, finalStatus, now); err != nil {
		return err
	}
	slip.Status = finalStatus
	slip.SettledAt = &now

	// Handle Payout
	if finalStatus == domain.BetStatusWon || finalStatus == domain.BetStatusVoid {
		var payout int64
		var reason string
		if finalStatus == domain.BetStatusWon {
			payout = slip.PotentialPayoutCents
			reason = "Bet Won Payout"
		} else {
			payout = slip.TotalStakeCents // Refund stake on void
			reason = "Bet Voided Refund"
		}

		refID := fmt.Sprintf("payout_%s", slipID)
		if err := uc.walletGateway.CreditFunds(ctx, slip.UserID, payout, refID, reason); err != nil {
			uc.log.Error("failed to credit winnings", zap.String("slip_id", slipID), zap.Error(err))
			// Needs manual intervention or background retry in production
		}
	}

	// Publish bet.settled event
	if pubErr := uc.publisher.PublishBetSettled(ctx, slip); pubErr != nil {
		uc.log.Error("failed to publish bet.settled event", zap.String("slip_id", slipID), zap.Error(pubErr))
	}

	return nil
}
