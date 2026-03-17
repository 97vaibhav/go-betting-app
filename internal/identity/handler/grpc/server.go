package grpc

import (
	"context"

	"google.golang.org/protobuf/types/known/timestamppb"

	identityv1 "github.com/97vaibhav/go-betting-app/gen/go/identity/v1"
	"github.com/97vaibhav/go-betting-app/internal/identity/domain"
	"github.com/97vaibhav/go-betting-app/internal/identity/usecase"
	apperr "github.com/97vaibhav/go-betting-app/pkg/errors"
)

type Server struct {
	identityv1.UnimplementedIdentityServiceServer
	uc usecase.IdentityUseCase
}

func NewServer(uc usecase.IdentityUseCase) *Server {
	return &Server{uc: uc}
}

func (s *Server) Register(ctx context.Context, req *identityv1.RegisterRequest) (*identityv1.RegisterResponse, error) {
	result, err := s.uc.Register(ctx, usecase.RegisterParams{
		Email:    req.GetEmail(),
		Mobile:   req.GetMobile(),
		Password: req.GetPassword(),
		FullName: req.GetFullName(),
		DOB:      req.GetDob(),
		Country:  req.GetCountry(),
		Currency: req.GetCurrency(),
	})
	if err != nil {
		return nil, apperr.ToGRPCStatus(err)
	}

	return &identityv1.RegisterResponse{
		User:         domainUserToProto(result.User),
		AccessToken:  result.AccessToken,
		RefreshToken: result.RefreshToken,
	}, nil
}

func (s *Server) Login(ctx context.Context, req *identityv1.LoginRequest) (*identityv1.LoginResponse, error) {
	result, err := s.uc.Login(ctx, usecase.LoginParams{
		Email:    req.GetEmail(),
		Password: req.GetPassword(),
	})
	if err != nil {
		return nil, apperr.ToGRPCStatus(err)
	}

	return &identityv1.LoginResponse{
		User:         domainUserToProto(result.User),
		AccessToken:  result.AccessToken,
		RefreshToken: result.RefreshToken,
	}, nil
}

func (s *Server) ValidateToken(ctx context.Context, req *identityv1.ValidateTokenRequest) (*identityv1.ValidateTokenResponse, error) {
	result, err := s.uc.ValidateToken(ctx, req.GetAccessToken())
	if err != nil {
		return nil, apperr.ToGRPCStatus(err)
	}

	return &identityv1.ValidateTokenResponse{
		Valid:  result.Valid,
		UserId: result.UserID,
		Email:  result.Email,
	}, nil
}

func (s *Server) GetUser(ctx context.Context, req *identityv1.GetUserRequest) (*identityv1.GetUserResponse, error) {
	user, err := s.uc.GetUser(ctx, req.GetUserId())
	if err != nil {
		return nil, apperr.ToGRPCStatus(err)
	}

	return &identityv1.GetUserResponse{
		User: domainUserToProto(user),
	}, nil
}

func domainUserToProto(u *domain.User) *identityv1.User {
	return &identityv1.User{
		UserId:     u.ID,
		Email:      u.Email,
		Mobile:     u.Mobile,
		FullName:   u.FullName,
		Dob:        u.DOB.Format("2006-01-02"),
		Country:    u.Country,
		Currency:   u.Currency,
		KycStatus:  identityv1.KYCStatus(u.KYCStatus),
		IsVerified: u.IsVerified,
		CreatedAt:  timestamppb.New(u.CreatedAt),
		UpdatedAt:  timestamppb.New(u.UpdatedAt),
	}
}
