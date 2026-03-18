package grpc

import (
	"context"

	"go.uber.org/zap"
	"google.golang.org/grpc"

	walletv1 "github.com/97vaibhav/go-betting-app/gen/go/wallet/v1"
	"github.com/97vaibhav/go-betting-app/internal/betting/domain"
	apperr "github.com/97vaibhav/go-betting-app/pkg/errors"
)

type walletGateway struct {
	client walletv1.WalletServiceClient
	log    *zap.Logger
}

func NewWalletGateway(conn grpc.ClientConnInterface, log *zap.Logger) domain.WalletGateway {
	return &walletGateway{
		client: walletv1.NewWalletServiceClient(conn),
		log:    log.Named("betting.gateway.wallet"),
	}
}

func (g *walletGateway) ReserveFunds(ctx context.Context, userID string, amountCents int64, referenceID string, description string) error {
	const op = "gateway.Wallet.ReserveFunds"

	req := &walletv1.ReserveFundsRequest{
		UserId:      userID,
		AmountCents: amountCents,
		ReferenceId: referenceID,
		Description: description,
	}

	res, err := g.client.ReserveFunds(ctx, req)
	if err != nil {
		g.log.Error("failed to reserve funds", zap.String("user_id", userID), zap.Error(err))
		return apperr.Internal(op, err)
	}

	if !res.Success {
		return apperr.Validation(op, "insufficient funds or reservation failed")
	}

	return nil
}

func (g *walletGateway) CreditFunds(ctx context.Context, userID string, amountCents int64, referenceID string, description string) error {
	const op = "gateway.Wallet.CreditFunds"

	req := &walletv1.CreditFundsRequest{
		UserId:        userID,
		AmountCents:   amountCents,
		ReferenceId:   referenceID,
		ReferenceType: walletv1.ReferenceType_REFERENCE_TYPE_BET,
		Description:   description,
	}

	res, err := g.client.CreditFunds(ctx, req)
	if err != nil {
		g.log.Error("failed to credit funds", zap.String("user_id", userID), zap.Error(err))
		return apperr.Internal(op, err)
	}

	if !res.Success {
		return apperr.Internal(op, err)
	}

	return nil
}
