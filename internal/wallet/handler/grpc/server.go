package grpc

import (
	"context"

	"google.golang.org/protobuf/types/known/timestamppb"

	walletv1 "github.com/97vaibhav/go-betting-app/gen/go/wallet/v1"
	"github.com/97vaibhav/go-betting-app/internal/wallet/domain"
	"github.com/97vaibhav/go-betting-app/internal/wallet/usecase"
	apperr "github.com/97vaibhav/go-betting-app/pkg/errors"
)

type Server struct {
	walletv1.UnimplementedWalletServiceServer
	uc usecase.WalletUseCase
}

func NewServer(uc usecase.WalletUseCase) *Server {
	return &Server{uc: uc}
}

func (s *Server) GetBalance(ctx context.Context, req *walletv1.GetBalanceRequest) (*walletv1.GetBalanceResponse, error) {
	w, err := s.uc.GetBalance(ctx, req.GetUserId())
	if err != nil {
		return nil, apperr.ToGRPCStatus(err)
	}
	return &walletv1.GetBalanceResponse{Wallet: domainWalletToProto(w)}, nil
}

func (s *Server) ReserveFunds(ctx context.Context, req *walletv1.ReserveFundsRequest) (*walletv1.ReserveFundsResponse, error) {
	tx, err := s.uc.ReserveFunds(ctx, usecase.ReserveFundsParams{
		UserID:      req.GetUserId(),
		AmountCents: req.GetAmountCents(),
		// Phase 3 proto does not carry reference_type for reservations.
		ReferenceType: domain.ReferenceTypeUnspecified,
		ReferenceID:   req.GetReferenceId(),
		Description:   req.GetDescription(),
	})
	if err != nil {
		return nil, apperr.ToGRPCStatus(err)
	}
	return &walletv1.ReserveFundsResponse{
		Success:     true,
		Transaction: domainTxToProto(tx),
	}, nil
}

func (s *Server) DebitFunds(ctx context.Context, req *walletv1.DebitFundsRequest) (*walletv1.DebitFundsResponse, error) {
	tx, err := s.uc.DebitFunds(ctx, usecase.DebitFundsParams{
		UserID:        req.GetUserId(),
		AmountCents:   req.GetAmountCents(),
		ReferenceType: protoReferenceTypeToDomain(req.GetReferenceType()),
		ReferenceID:   req.GetReferenceId(),
		Description:   req.GetDescription(),
	})
	if err != nil {
		return nil, apperr.ToGRPCStatus(err)
	}
	return &walletv1.DebitFundsResponse{
		Success:     true,
		Transaction: domainTxToProto(tx),
	}, nil
}

func (s *Server) CreditFunds(ctx context.Context, req *walletv1.CreditFundsRequest) (*walletv1.CreditFundsResponse, error) {
	tx, err := s.uc.CreditFunds(ctx, usecase.CreditFundsParams{
		UserID:        req.GetUserId(),
		AmountCents:   req.GetAmountCents(),
		ReferenceType: protoReferenceTypeToDomain(req.GetReferenceType()),
		ReferenceID:   req.GetReferenceId(),
		Description:   req.GetDescription(),
	})
	if err != nil {
		return nil, apperr.ToGRPCStatus(err)
	}
	return &walletv1.CreditFundsResponse{
		Success:     true,
		Transaction: domainTxToProto(tx),
	}, nil
}

func domainWalletToProto(w *domain.Wallet) *walletv1.Wallet {
	if w == nil {
		return nil
	}
	return &walletv1.Wallet{
		WalletId:          w.ID,
		UserId:            w.UserID,
		Currency:          w.Currency,
		RealBalanceCents:  w.RealBalanceCents,
		BonusBalanceCents: w.BonusBalanceCents,
		Version:           int32(w.Version),
		CreatedAt:         timestamppb.New(w.CreatedAt),
		UpdatedAt:         timestamppb.New(w.UpdatedAt),
	}
}

func domainTxToProto(tx *domain.WalletTransaction) *walletv1.WalletTransaction {
	if tx == nil {
		return nil
	}
	return &walletv1.WalletTransaction{
		TxId:              tx.ID,
		WalletId:          tx.WalletID,
		Type:              domainTxTypeToProto(tx.Type),
		AmountCents:       tx.AmountCents,
		BalanceAfterCents: tx.BalanceAfterCents,
		ReferenceId:       tx.ReferenceID,
		ReferenceType:     domainReferenceTypeToProto(tx.ReferenceType),
		Description:       tx.Description,
		CreatedAt:         timestamppb.New(tx.CreatedAt),
	}
}

func protoReferenceTypeToDomain(t walletv1.ReferenceType) domain.ReferenceType {
	switch t {
	case walletv1.ReferenceType_REFERENCE_TYPE_BET:
		return domain.ReferenceTypeBet
	case walletv1.ReferenceType_REFERENCE_TYPE_DEPOSIT:
		return domain.ReferenceTypeDeposit
	case walletv1.ReferenceType_REFERENCE_TYPE_WITHDRAWAL:
		return domain.ReferenceTypeWithdrawal
	case walletv1.ReferenceType_REFERENCE_TYPE_PAYOUT:
		return domain.ReferenceTypePayout
	default:
		return domain.ReferenceTypeUnspecified
	}
}

func domainReferenceTypeToProto(t domain.ReferenceType) walletv1.ReferenceType {
	switch t {
	case domain.ReferenceTypeBet:
		return walletv1.ReferenceType_REFERENCE_TYPE_BET
	case domain.ReferenceTypeDeposit:
		return walletv1.ReferenceType_REFERENCE_TYPE_DEPOSIT
	case domain.ReferenceTypeWithdrawal:
		return walletv1.ReferenceType_REFERENCE_TYPE_WITHDRAWAL
	case domain.ReferenceTypePayout:
		return walletv1.ReferenceType_REFERENCE_TYPE_PAYOUT
	default:
		return walletv1.ReferenceType_REFERENCE_TYPE_UNSPECIFIED
	}
}

func domainTxTypeToProto(t domain.TransactionType) walletv1.TransactionType {
	switch t {
	case domain.TransactionTypeCredit:
		return walletv1.TransactionType_TRANSACTION_TYPE_CREDIT
	case domain.TransactionTypeDebit:
		return walletv1.TransactionType_TRANSACTION_TYPE_DEBIT
	default:
		return walletv1.TransactionType_TRANSACTION_TYPE_UNSPECIFIED
	}
}

