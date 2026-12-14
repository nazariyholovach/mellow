package domain

import (
	"errors"

	"github.com/nazariyholovach/mellow/apps/api/internal/shared/kernel"
)

var (
	ErrUserNotFound      = errors.New("user not found")
	ErrUserAlreadyExists = errors.New("user already exists")
)

type User struct {
	id              kernel.UUID
	email           kernel.Email
	emailVerifiedAt *kernel.Timestamp
	createdAt       kernel.Timestamp
	updatedAt       kernel.Timestamp
	deletedAt       *kernel.Timestamp
}

type RehydrateUserParams struct {
	ID              kernel.UUID
	Email           kernel.Email
	EmailVerifiedAt *kernel.Timestamp
	CreatedAt       kernel.Timestamp
	UpdatedAt       kernel.Timestamp
	DeletedAt       *kernel.Timestamp
}

func RehydrateUser(params RehydrateUserParams) *User {
	return &User{
		id:              params.ID,
		email:           params.Email,
		emailVerifiedAt: params.EmailVerifiedAt,
		createdAt:       params.CreatedAt,
		updatedAt:       params.UpdatedAt,
		deletedAt:       params.DeletedAt,
	}
}

func (u *User) ID() kernel.UUID {
	return u.id
}

func (u *User) Email() kernel.Email {
	return u.email
}

func (u *User) EmailVerifiedAt() *kernel.Timestamp {
	return u.emailVerifiedAt
}

func (u *User) CreatedAt() kernel.Timestamp {
	return u.createdAt
}

func (u *User) UpdatedAt() kernel.Timestamp {
	return u.updatedAt
}

func (u *User) DeletedAt() *kernel.Timestamp {
	return u.deletedAt
}
