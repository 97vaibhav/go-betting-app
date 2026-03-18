package grpc

import (
	"context"
	"strconv"

	"google.golang.org/protobuf/types/known/timestamppb"

	bettingv1 "github.com/97vaibhav/go-betting-app/gen/go/betting/v1"
	"github.com/97vaibhav/go-betting-app/internal/betting/domain"
	"github.com/97vaibhav/go-betting-app/internal/betting/usecase"
	apperr "github.com/97vaibhav/go-betting-app/pkg/errors"
)

type BettingUseCase interface {
	PlaceBet(ctx context.Context, p usecase.PlaceBetParams) (*domain.BetSlip, error)
	GetBet(ctx context.Context, slipID string) (*domain.BetSlip, error)
	GetBetHistory(ctx context.Context, userID string, status *domain.BetStatus, limit int, pageToken string) ([]domain.BetSlip, string, error)
}

type Server struct {
	bettingv1.UnimplementedBettingServiceServer
	uc BettingUseCase
}

func NewServer(uc BettingUseCase) *Server {
	return &Server{uc: uc}
}

func (s *Server) PlaceBet(ctx context.Context, req *bettingv1.PlaceBetRequest) (*bettingv1.PlaceBetResponse, error) {
	legs := make([]usecase.PlaceBetLegParam, len(req.Legs))
	for i, l := range req.Legs {
		legs[i] = usecase.PlaceBetLegParam{
			SelectionID: l.SelectionId,
			EventID:     l.EventId,
			MarketType:  l.MarketType,
			StakeCents:  l.StakeCents,
		}
	}

	params := usecase.PlaceBetParams{
		UserID:          req.UserId,
		BetType:         domain.BetType(req.BetType),
		TotalStakeCents: req.TotalStakeCents,
		IdempotencyKey:  req.IdempotencyKey,
		Legs:            legs,
	}

	slip, err := s.uc.PlaceBet(ctx, params)
	if err != nil {
		return nil, apperr.ToGRPCStatus(err)
	}

	return &bettingv1.PlaceBetResponse{
		BetSlip: mapDomainSlipToProto(slip),
	}, nil
}

func (s *Server) GetBet(ctx context.Context, req *bettingv1.GetBetRequest) (*bettingv1.GetBetResponse, error) {
	slip, err := s.uc.GetBet(ctx, req.SlipId)
	if err != nil {
		return nil, apperr.ToGRPCStatus(err)
	}

	return &bettingv1.GetBetResponse{
		BetSlip: mapDomainSlipToProto(slip),
	}, nil
}

func (s *Server) GetBetHistory(ctx context.Context, req *bettingv1.GetBetHistoryRequest) (*bettingv1.GetBetHistoryResponse, error) {
	var status *domain.BetStatus
	if req.Status != bettingv1.BetStatus_BET_STATUS_UNSPECIFIED {
		s := domain.BetStatus(req.Status)
		status = &s
	}

	slips, nextToken, err := s.uc.GetBetHistory(ctx, req.UserId, status, int(req.PageSize), req.PageToken)
	if err != nil {
		return nil, apperr.ToGRPCStatus(err)
	}

	var protoSlips []*bettingv1.BetSlip
	for i := range slips {
		protoSlips = append(protoSlips, mapDomainSlipToProto(&slips[i]))
	}

	return &bettingv1.GetBetHistoryResponse{
		BetSlips:      protoSlips,
		NextPageToken: nextToken,
	}, nil
}

func mapDomainSlipToProto(slip *domain.BetSlip) *bettingv1.BetSlip {
	if slip == nil {
		return nil
	}

	legs := make([]*bettingv1.BetLeg, len(slip.Legs))
	for i, l := range slip.Legs {
		legs[i] = &bettingv1.BetLeg{
			LegId:           l.ID,
			SlipId:          l.SlipID,
			SelectionId:     l.SelectionID,
			EventId:         l.EventID,
			MarketType:      l.MarketType,
			SelectionName:   l.SelectionName,
			OddsAtPlacement: strconv.FormatFloat(l.OddsAtPlacement, 'f', 4, 64),
			StakeCents:      l.StakeCents,
			Result:          bettingv1.LegResult(l.Result),
			CreatedAt:       timestamppb.New(l.CreatedAt),
		}
	}

	var settledAt *timestamppb.Timestamp
	if slip.SettledAt != nil {
		settledAt = timestamppb.New(*slip.SettledAt)
	}

	return &bettingv1.BetSlip{
		SlipId:               slip.ID,
		UserId:               slip.UserID,
		BetType:              bettingv1.BetType(slip.BetType),
		TotalStakeCents:      slip.TotalStakeCents,
		PotentialPayoutCents: slip.PotentialPayoutCents,
		Status:               bettingv1.BetStatus(slip.Status),
		Legs:                 legs,
		CreatedAt:            timestamppb.New(slip.CreatedAt),
		SettledAt:            settledAt,
	}
}
