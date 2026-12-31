package repository

import (
	"context"

	"github.com/nomad-port/api/db/sqlcgen"
	"github.com/nomad-port/api/internal/platform/postgres"
)

type UserRepository struct {
	writer *sqlcgen.Queries
	reader *sqlcgen.Queries
}

func NewUserRepository(pools *postgres.Pools) *UserRepository {
	return &UserRepository{
		writer: sqlcgen.New(pools.Writer),
		reader: sqlcgen.New(pools.Reader),
	}
}

func (r *UserRepository) Create(ctx context.Context, arg sqlcgen.CreateUserParams) (sqlcgen.User, error) {
	return r.writer.CreateUser(ctx, arg)
}

func (r *UserRepository) GetByID(ctx context.Context, id int64) (sqlcgen.User, error) {
	return r.reader.GetUserByID(ctx, id)
}

func (r *UserRepository) GetByEmail(ctx context.Context, email string) (sqlcgen.User, error) {
	return r.reader.GetUserByEmail(ctx, email)
}

func (r *UserRepository) UpdatePreferences(ctx context.Context, id int64, prefs []byte) (sqlcgen.User, error) {
	return r.writer.UpdateUserPreferences(ctx, id, prefs)
}

func (r *UserRepository) UpdateProfile(ctx context.Context, id int64, displayName string, phone *string, prefs []byte) (sqlcgen.User, error) {
	return r.writer.UpdateUserProfile(ctx, id, displayName, phone, prefs)
}

func (r *UserRepository) UpdatePassword(ctx context.Context, id int64, hash string) error {
	return r.writer.UpdateUserPassword(ctx, id, hash)
}
