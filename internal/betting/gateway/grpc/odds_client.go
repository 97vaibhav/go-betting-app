package grpc

import (
	"context"
	"strconv"

	"go.uber.org/zap"
	"google.golang.org/grpc"

	oddsv1 "github.com/97vaibhav/go-betting-app/gen/go/odds/v1"
	"github.com/97vaibhav/go-betting-app/internal/betting/domain"
	apperr "github.com/97vaibhav/go-betting-app/pkg/errors"
)

type oddsGateway struct {
	client oddsv1.OddsServiceClient
	log    *zap.Logger
}

func NewOddsGateway(conn grpc.ClientConnInterface, log *zap.Logger) domain.OddsGateway {
	return &oddsGateway{
		client: oddsv1.NewOddsServiceClient(conn),
		log:    log.Named("betting.gateway.odds"),
	}
}

func (g *oddsGateway) VerifySelection(ctx context.Context, selectionID string, eventID string) (*domain.OddsSelectionInfo, error) {
	const op = "gateway.Odds.VerifySelection"

	req := &oddsv1.GetSelectionRequest{
		SelectionId: selectionID,
	}

	res, err := g.client.GetSelection(ctx, req)
	if err != nil {
		g.log.Error("failed to verify selection from odds service", zap.String("selection_id", selectionID), zap.Error(err))
		return nil, apperr.Internal(op, err)
	}

	if res.Selection == nil {
		return nil, apperr.NotFound(op, "selection not found in odds service")
	}

	s := res.Selection
	oddsDec, err := strconv.ParseFloat(s.OddsDecimal, 64)
	if err != nil {
		return nil, apperr.Internal(op, err)
	}

	marketReq := &oddsv1.GetMarketsRequest{EventId: eventID}
	mRes, err := g.client.GetMarkets(ctx, marketReq)
	if err != nil {
		return nil, apperr.Internal(op, err)
	}

	var mStatus string
	var mType string
	for _, m := range mRes.Markets {
		if m.MarketId == s.MarketId {
			mStatus = m.Status.String()
			mType = m.MarketType
			break
		}
	}

	return &domain.OddsSelectionInfo{
		SelectionID:  s.SelectionId,
		EventID:      eventID,
		MarketType:   mType,
		Name:         s.Name,
		OddsDecimal:  oddsDec,
		MarketStatus: mStatus,
	}, nil
}
