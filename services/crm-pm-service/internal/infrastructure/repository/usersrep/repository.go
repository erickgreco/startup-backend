package usersrep

import (
	"context"
	"fmt"
	"time"

	"github.com/erickgreco/startup-backend/services/crm-pm-service/internal/domain/usermod"
	"github.com/erickgreco/startup-backend/services/crm-pm-service/internal/infrastructure/repository/pgerr"
	"github.com/erickgreco/startup-backend/services/crm-pm-service/internal/infrastructure/repository/sqlgen"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	userProfQueryDuration = time.Second * 5
)

type UserProfileRepository struct {
	queries *sqlgen.Queries
}

func NewUserProfileRepository(pool *pgxpool.Pool) *UserProfileRepository {
	return &UserProfileRepository{
		queries: sqlgen.New(pool),
	}
}

func (r *UserProfileRepository) CreateUserProfile(ctx context.Context, up *usermod.UserProfile) (*usermod.UserProfile, error) {
	ctx, cancel := context.WithTimeout(ctx, userProfQueryDuration)
	defer cancel()

	row, err := r.queries.CreateUserProfile(ctx, userProfileDomainToGen(up))
	if err != nil {
		return nil, fmt.Errorf("user profile repo: create user profile: %w", pgerr.Translate(err))
	}

	return genToUserProfileDomain(row), nil
}
