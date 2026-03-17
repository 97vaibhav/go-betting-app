package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/97vaibhav/go-betting-app/internal/identity/domain"
	apperr "github.com/97vaibhav/go-betting-app/pkg/errors"
)

type UserRepository struct {
	db  *gorm.DB
	log *zap.Logger
}

func NewUserRepository(db *gorm.DB, log *zap.Logger) domain.UserRepository {
	return &UserRepository{db: db, log: log.Named("identity.repo")}
}

func (r *UserRepository) Create(ctx context.Context, user *domain.User) error {
	const op = "postgres.Create"

	if err := r.db.WithContext(ctx).Create(user).Error; err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			r.log.Warn("duplicate key on user insert",
				zap.String("op", op),
				zap.String("user_id", user.ID),
				zap.String("email", user.Email),
				zap.String("constraint", pgErr.ConstraintName),
			)
			return apperr.Conflict(op, "email or mobile already exists")
		}
		r.log.Error("db insert failed",
			zap.String("op", op),
			zap.String("user_id", user.ID),
			zap.Error(err),
		)
		return apperr.Internal(op, err)
	}
	return nil
}

func (r *UserRepository) GetByID(ctx context.Context, id string) (*domain.User, error) {
	const op = "postgres.GetByID"

	var user domain.User
	if err := r.db.WithContext(ctx).Where("user_id = ?", id).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			r.log.Warn("user not found", zap.String("op", op), zap.String("user_id", id))
			return nil, apperr.NotFound(op, "user not found")
		}
		r.log.Error("db query failed", zap.String("op", op), zap.String("user_id", id), zap.Error(err))
		return nil, apperr.Internal(op, err)
	}
	return &user, nil
}

func (r *UserRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	const op = "postgres.GetByEmail"

	var user domain.User
	if err := r.db.WithContext(ctx).Where("email = ?", email).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			r.log.Warn("user not found by email", zap.String("op", op), zap.String("email", email))
			return nil, apperr.NotFound(op, "user not found")
		}
		r.log.Error("db query failed", zap.String("op", op), zap.String("email", email), zap.Error(err))
		return nil, apperr.Internal(op, err)
	}
	return &user, nil
}

func (r *UserRepository) UpdateKYC(ctx context.Context, id string, status domain.KYCStatus) error {
	const op = "postgres.UpdateKYC"

	result := r.db.WithContext(ctx).
		Model(&domain.User{}).
		Where("user_id = ?", id).
		Update("kyc_status", status)

	if result.Error != nil {
		r.log.Error("db update failed", zap.String("op", op), zap.String("user_id", id), zap.Error(result.Error))
		return apperr.Internal(op, result.Error)
	}
	if result.RowsAffected == 0 {
		r.log.Warn("user not found for kyc update", zap.String("op", op), zap.String("user_id", id))
		return apperr.NotFound(op, "user not found")
	}
	return nil
}
