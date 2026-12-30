package repository

import (
	"context"

	"github.com/nomad-port/api/db/sqlcgen"
	"github.com/nomad-port/api/internal/platform/postgres"
)

type CompanyRepository struct {
	writer *sqlcgen.Queries
	reader *sqlcgen.Queries
}

func NewCompanyRepository(pools *postgres.Pools) *CompanyRepository {
	return &CompanyRepository{
		writer: sqlcgen.New(pools.Writer),
		reader: sqlcgen.New(pools.Reader),
	}
}

func (r *CompanyRepository) Create(ctx context.Context, arg sqlcgen.CreateCompanyParams) (sqlcgen.Company, error) {
	return r.writer.CreateCompany(ctx, arg)
}

func (r *CompanyRepository) GetByID(ctx context.Context, id int64) (sqlcgen.Company, error) {
	return r.reader.GetCompanyByID(ctx, id)
}

func (r *CompanyRepository) GetBySlug(ctx context.Context, slug string) (sqlcgen.Company, error) {
	return r.reader.GetCompanyBySlug(ctx, slug)
}

func (r *CompanyRepository) List(ctx context.Context, arg sqlcgen.ListCompaniesParams) ([]sqlcgen.ListCompaniesRow, error) {
	return r.reader.ListCompanies(ctx, arg)
}

func (r *CompanyRepository) ListPending(ctx context.Context, limit, offset int32) ([]sqlcgen.Company, error) {
	return r.reader.ListPendingCompanies(ctx, limit, offset)
}

func (r *CompanyRepository) UpdateVerification(ctx context.Context, arg sqlcgen.UpdateCompanyVerificationParams) (sqlcgen.Company, error) {
	return r.writer.UpdateCompanyVerification(ctx, arg)
}

func (r *CompanyRepository) UpdateTrustScore(ctx context.Context, id int64, score int16) error {
	return r.writer.UpdateCompanyTrustScore(ctx, id, score)
}
