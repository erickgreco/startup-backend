package usermod

import "context"

type UserProfileRepository interface {
	CreateUserProfile(ctx context.Context, up *UserProfile) (*UserProfile, error)
}

type UserProfileService interface {
	CreateUserProfile(ctx context.Context, up *UserProfile) (*UserProfile, error)
}
