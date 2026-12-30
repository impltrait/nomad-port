package repository

import (
	"context"

	"github.com/nomad-port/api/db/sqlcgen"
	"github.com/nomad-port/api/internal/platform/postgres"
)

type EmployerRepository struct {
	pools  *postgres.Pools
	writer *sqlcgen.Queries
	reader *sqlcgen.Queries
}

func NewEmployerRepository(pools *postgres.Pools) *EmployerRepository {
	return &EmployerRepository{
		pools:  pools,
		writer: sqlcgen.New(pools.Writer),
		reader: sqlcgen.New(pools.Reader),
	}
}

func (r *EmployerRepository) GetActiveCompanyByUserID(ctx context.Context, userID int64) (sqlcgen.Company, error) {
	return r.reader.GetActiveCompanyByUserID(ctx, userID)
}

func (r *EmployerRepository) GetCompanyByID(ctx context.Context, companyID int64) (sqlcgen.Company, error) {
	return r.reader.GetCompanyByID(ctx, companyID)
}

func (r *EmployerRepository) CreateCompanyWithOwnerTx(ctx context.Context, arg sqlcgen.SubmitCompanyKYBParams) (sqlcgen.Company, error) {
	tx, err := r.pools.Writer.Begin(ctx)
	if err != nil {
		return sqlcgen.Company{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	txq := sqlcgen.New(tx)
	company, err := txq.CreateCompanyKYB(ctx, arg)
	if err != nil {
		return sqlcgen.Company{}, err
	}
	if _, err := txq.AddCompanyMember(ctx, company.ID, arg.OwnerUserID, "owner", arg.ContactTitle); err != nil {
		return sqlcgen.Company{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return sqlcgen.Company{}, err
	}
	return company, nil
}

func (r *EmployerRepository) UpdateCompanyKYB(ctx context.Context, companyID int64, arg sqlcgen.SubmitCompanyKYBParams, nextStatus string) (sqlcgen.Company, error) {
	return r.writer.UpdateCompanyKYB(ctx, companyID, arg, nextStatus)
}

func (r *EmployerRepository) ListCompanyJobs(ctx context.Context, companyID int64, limit, offset int32) ([]sqlcgen.Job, error) {
	return r.reader.ListJobsByCompany(ctx, companyID, limit, offset)
}

func (r *EmployerRepository) GetJobByID(ctx context.Context, jobID int64) (sqlcgen.Job, error) {
	return r.reader.GetJobFullByID(ctx, jobID)
}

func (r *EmployerRepository) CreateJob(ctx context.Context, arg sqlcgen.CreateJobParams) (sqlcgen.Job, error) {
	return r.writer.CreateJob(ctx, arg)
}

func (r *EmployerRepository) UpdateJob(ctx context.Context, arg sqlcgen.UpdateEmployerJobParams) (sqlcgen.Job, error) {
	return r.writer.UpdateEmployerJob(ctx, arg)
}

func (r *EmployerRepository) SubmitJob(ctx context.Context, jobID, companyID int64) (sqlcgen.Job, error) {
	return r.writer.SubmitJobForReview(ctx, jobID, companyID)
}

func (r *EmployerRepository) CloseJob(ctx context.Context, jobID, companyID int64) (sqlcgen.Job, error) {
	return r.writer.CloseEmployerJob(ctx, jobID, companyID)
}

func (r *EmployerRepository) ListCompaniesForReview(ctx context.Context, status *string, limit, offset int32) ([]sqlcgen.Company, error) {
	return r.reader.ListCompaniesForReview(ctx, status, limit, offset)
}

func (r *EmployerRepository) ListJobsForReview(ctx context.Context, status *string, limit, offset int32) ([]sqlcgen.JobReviewQueueRow, error) {
	return r.reader.ListJobsForReview(ctx, status, limit, offset)
}

func (r *EmployerRepository) ListAuditLogs(ctx context.Context, targetType *string, limit, offset int32) ([]sqlcgen.AuditLog, error) {
	return r.reader.ListAuditLogs(ctx, targetType, limit, offset)
}

func (r *EmployerRepository) ModerateCompanyTx(
	ctx context.Context,
	companyID int64,
	nextStatus, reason string,
	operatorID int64,
	trustScore int16,
	isOutsourcing bool,
	cascadeClose bool,
	auditAction, fromStatus string,
	meta []byte,
) (sqlcgen.Company, []string, error) {
	tx, err := r.pools.Writer.Begin(ctx)
	if err != nil {
		return sqlcgen.Company{}, nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	txq := sqlcgen.New(tx)
	company, err := txq.UpdateCompanyReviewStatus(ctx, companyID, nextStatus, reason, operatorID, trustScore, isOutsourcing)
	if err != nil {
		return sqlcgen.Company{}, nil, err
	}

	var closedSlugs []string
	if cascadeClose {
		closedSlugs, err = txq.CascadeCloseCompanyJobs(ctx, companyID)
		if err != nil {
			return sqlcgen.Company{}, nil, err
		}
	}

	if _, err := txq.InsertAuditLog(ctx, sqlcgen.InsertAuditLogParams{
		OperatorID: operatorID,
		TargetType: "company",
		TargetID:   companyID,
		Action:     auditAction,
		FromStatus: fromStatus,
		ToStatus:   nextStatus,
		Reason:     reason,
		Metadata:   meta,
	}); err != nil {
		return sqlcgen.Company{}, nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return sqlcgen.Company{}, nil, err
	}
	return company, closedSlugs, nil
}

func (r *EmployerRepository) ModerateJobTx(
	ctx context.Context,
	jobID int64,
	nextStatus, reason string,
	operatorID int64,
	auditAction, fromStatus string,
	meta []byte,
) (sqlcgen.Job, error) {
	tx, err := r.pools.Writer.Begin(ctx)
	if err != nil {
		return sqlcgen.Job{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	txq := sqlcgen.New(tx)
	job, err := txq.ModerateJob(ctx, jobID, nextStatus, reason, operatorID)
	if err != nil {
		return sqlcgen.Job{}, err
	}
	if _, err := txq.InsertAuditLog(ctx, sqlcgen.InsertAuditLogParams{
		OperatorID: operatorID,
		TargetType: "job",
		TargetID:   jobID,
		Action:     auditAction,
		FromStatus: fromStatus,
		ToStatus:   nextStatus,
		Reason:     reason,
		Metadata:   meta,
	}); err != nil {
		return sqlcgen.Job{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return sqlcgen.Job{}, err
	}
	return job, nil
}

func (r *EmployerRepository) InsertAuditLog(ctx context.Context, arg sqlcgen.InsertAuditLogParams) error {
	_, err := r.writer.InsertAuditLog(ctx, arg)
	return err
}

func (r *EmployerRepository) IsUSCCBlacklisted(ctx context.Context, uscc string) (bool, error) {
	return r.reader.IsBlacklisted(ctx, "uscc", uscc)
}

func (r *EmployerRepository) BlacklistUSCC(ctx context.Context, uscc, reason string, operatorID int64) error {
	return r.writer.UpsertBlacklistEntry(ctx, "uscc", uscc, reason, operatorID)
}

func (r *EmployerRepository) AddFavorite(ctx context.Context, userID, jobID int64) error {
	return r.writer.AddFavorite(ctx, userID, jobID)
}

func (r *EmployerRepository) RemoveFavorite(ctx context.Context, userID, jobID int64) error {
	return r.writer.RemoveFavorite(ctx, userID, jobID)
}

func (r *EmployerRepository) ListFavoriteJobIDs(ctx context.Context, userID int64) ([]int64, error) {
	return r.reader.ListFavoriteJobIDs(ctx, userID)
}
