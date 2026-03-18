package grpc

import (
	"context"
	"fmt"

	"google.golang.org/protobuf/types/known/timestamppb"

	oddsv1 "github.com/97vaibhav/go-betting-app/gen/go/odds/v1"
	"github.com/97vaibhav/go-betting-app/internal/odds/domain"
	"github.com/97vaibhav/go-betting-app/internal/odds/usecase"
	apperr "github.com/97vaibhav/go-betting-app/pkg/errors"
)

type Server struct {
	oddsv1.UnimplementedOddsServiceServer
	uc *usecase.OddsUseCase
}

func NewServer(uc *usecase.OddsUseCase) *Server {
	return &Server{uc: uc}
}

func (s *Server) GetEvents(ctx context.Context, req *oddsv1.GetEventsRequest) (*oddsv1.GetEventsResponse, error) {
	status := domain.EventStatus(req.GetStatus())
	comp := req.GetCompetition()

	var statusFilter *domain.EventStatus
	if status != domain.EventStatusUnspecified {
		statusFilter = &status
	}
	var compFilter *string
	if comp != "" {
		compFilter = &comp
	}

	result, err := s.uc.GetEvents(ctx, statusFilter, compFilter, req.GetPageSize(), req.GetPageToken())
	if err != nil {
		return nil, apperr.ToGRPCStatus(err)
	}

	eventsProto := make([]*oddsv1.FootballEvent, 0, len(result.Events))
	for _, e := range result.Events {
		eventsProto = append(eventsProto, domainEventToProto(&e))
	}

	return &oddsv1.GetEventsResponse{
		Events:        eventsProto,
		NextPageToken: result.NextPageToken,
	}, nil
}

func (s *Server) GetMarkets(ctx context.Context, req *oddsv1.GetMarketsRequest) (*oddsv1.GetMarketsResponse, error) {
	result, err := s.uc.GetMarkets(ctx, req.GetEventId())
	if err != nil {
		return nil, apperr.ToGRPCStatus(err)
	}

	marketsProto := make([]*oddsv1.Market, 0, len(result))
	for _, m := range result {
		marketsProto = append(marketsProto, domainMarketToProto(&m))
	}

	return &oddsv1.GetMarketsResponse{
		Markets: marketsProto,
	}, nil
}

func (s *Server) GetSelection(ctx context.Context, req *oddsv1.GetSelectionRequest) (*oddsv1.GetSelectionResponse, error) {
	result, err := s.uc.GetSelection(ctx, req.GetSelectionId())
	if err != nil {
		return nil, apperr.ToGRPCStatus(err)
	}

	return &oddsv1.GetSelectionResponse{
		Selection: domainSelectionToProto(result),
	}, nil
}

func domainEventToProto(e *domain.FootballEvent) *oddsv1.FootballEvent {
	return &oddsv1.FootballEvent{
		EventId:     e.ID,
		HomeTeam:    e.HomeTeam,
		AwayTeam:    e.AwayTeam,
		Competition: e.Competition,
		KickOffTime: timestamppb.New(e.KickOffTime),
		Status:      oddsv1.EventStatus(e.Status),
		HomeScore:   e.HomeScore,
		AwayScore:   e.AwayScore,
		CreatedAt:   timestamppb.New(e.CreatedAt),
		UpdatedAt:   timestamppb.New(e.UpdatedAt),
	}
}

func domainMarketToProto(m *domain.Market) *oddsv1.Market {
	selectionsProto := make([]*oddsv1.Selection, 0, len(m.Selections))
	for _, s := range m.Selections {
		selectionsProto = append(selectionsProto, domainSelectionToProto(&s))
	}

	return &oddsv1.Market{
		MarketId:      m.ID,
		EventId:       m.EventID,
		MarketType:    m.MarketType,
		Status:        oddsv1.MarketStatus(m.Status),
		SuspendReason: m.SuspendReason,
		Selections:    selectionsProto,
		CreatedAt:     timestamppb.New(m.CreatedAt),
		UpdatedAt:     timestamppb.New(m.UpdatedAt),
	}
}

func domainSelectionToProto(s *domain.Selection) *oddsv1.Selection {
	return &oddsv1.Selection{
		SelectionId:   s.ID,
		MarketId:      s.MarketID,
		Name:          s.Name,
		OddsDecimal:   fmt.Sprintf("%.4f", s.OddsDecimal),
		OddsUpdatedAt: timestamppb.New(s.OddsUpdatedAt),
		CreatedAt:     timestamppb.New(s.CreatedAt),
	}
}

func (s *Server) UpdateEventResult(ctx context.Context, req *oddsv1.UpdateEventResultRequest) (*oddsv1.UpdateEventResultResponse, error) {
	event, err := s.uc.UpdateEventResult(ctx, req.GetEventId(), req.GetHomeScore(), req.GetAwayScore(), domain.EventStatus(req.GetStatus()))
	if err != nil {
		return nil, apperr.ToGRPCStatus(err)
	}

	return &oddsv1.UpdateEventResultResponse{
		Event: domainEventToProto(event),
	}, nil
}
