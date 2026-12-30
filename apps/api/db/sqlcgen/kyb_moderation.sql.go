package sqlcgen

import (
	"context"
	"time"
)

// ==================== Company KYB & Members ====================

const companySelectCols = `
	id, owner_user_id, slug, name, legal_name, uscc,
	business_license_url, website_url, wechat_mp_url, corporate_email, corporate_email_verified,
	contact_name, contact_title, is_overseas_entity, is_outsourcing_agency,
	verify_status, reject_reason, reviewed_by, reviewed_at, trust_score,
	logo_url, description, company_size, industry, headquarters,
	profile_extra, created_at, updated_at`

func scanCompany(row interface{ Scan(...any) error }, c *Company) error {
	return row.Scan(
		&c.ID, &c.OwnerUserID, &c.Slug, &c.Name, &c.LegalName, &c.Uscc,
		&c.BusinessLicenseUrl, &c.WebsiteUrl, &c.WechatMpUrl, &c.CorporateEmail, &c.CorporateEmailVerified,
		&c.ContactName, &c.ContactTitle, &c.IsOverseasEntity, &c.IsOutsourcingAgency,
		&c.VerifyStatus, &c.RejectReason, &c.ReviewedBy, &c.ReviewedAt, &c.TrustScore,
		&c.LogoUrl, &c.Description, &c.CompanySize, &c.Industry, &c.Headquarters,
		&c.ProfileExtra, &c.CreatedAt, &c.UpdatedAt,
	)
}

type SubmitCompanyKYBParams struct {
	OwnerUserID         int64
	Slug                string
	Name                string
	LegalName           string
	Uscc                *string
	BusinessLicenseUrl  string
	WebsiteUrl          string
	WechatMpUrl         string
	CorporateEmail      string
	ContactName         string
	ContactTitle        string
	IsOverseasEntity    bool
	IsOutsourcingAgency bool
	Description         string
	CompanySize         string
	Industry            string
	Headquarters        string
	ProfileExtra        []byte
}

func (q *Queries) CreateCompanyKYB(ctx context.Context, arg SubmitCompanyKYBParams) (Company, error) {
	extra := arg.ProfileExtra
	if len(extra) == 0 {
		extra = []byte("{}")
	}
	row := q.db.QueryRow(ctx, `
		INSERT INTO companies (
			owner_user_id, slug, name, legal_name, uscc,
			business_license_url, website_url, wechat_mp_url, corporate_email,
			contact_name, contact_title, is_overseas_entity, is_outsourcing_agency,
			verify_status, trust_score, description, company_size, industry, headquarters, profile_extra
		) VALUES (
			$1, $2, $3, $4, $5,
			$6, $7, $8, $9,
			$10, $11, $12, $13,
			'pending', 60, $14, $15, $16, $17, $18
		)
		RETURNING `+companySelectCols,
		arg.OwnerUserID, arg.Slug, arg.Name, arg.LegalName, arg.Uscc,
		arg.BusinessLicenseUrl, arg.WebsiteUrl, arg.WechatMpUrl, arg.CorporateEmail,
		arg.ContactName, arg.ContactTitle, arg.IsOverseasEntity, arg.IsOutsourcingAgency,
		arg.Description, arg.CompanySize, arg.Industry, arg.Headquarters, extra,
	)
	var c Company
	err := scanCompany(row, &c)
	return c, err
}

func (q *Queries) UpdateCompanyKYB(ctx context.Context, companyID int64, arg SubmitCompanyKYBParams, nextStatus string) (Company, error) {
	extra := arg.ProfileExtra
	if len(extra) == 0 {
		extra = []byte("{}")
	}
	row := q.db.QueryRow(ctx, `
		UPDATE companies
		SET name = $2,
		    legal_name = $3,
		    uscc = $4,
		    business_license_url = $5,
		    website_url = $6,
		    wechat_mp_url = $7,
		    corporate_email = $8,
		    contact_name = $9,
		    contact_title = $10,
		    is_overseas_entity = $11,
		    is_outsourcing_agency = $12,
		    description = $13,
		    company_size = $14,
		    industry = $15,
		    headquarters = $16,
		    profile_extra = $17,
		    verify_status = $18,
		    reject_reason = CASE WHEN $18 = 'pending' THEN '' ELSE reject_reason END
		WHERE id = $1
		RETURNING `+companySelectCols,
		companyID, arg.Name, arg.LegalName, arg.Uscc,
		arg.BusinessLicenseUrl, arg.WebsiteUrl, arg.WechatMpUrl, arg.CorporateEmail,
		arg.ContactName, arg.ContactTitle, arg.IsOverseasEntity, arg.IsOutsourcingAgency,
		arg.Description, arg.CompanySize, arg.Industry, arg.Headquarters, extra, nextStatus,
	)
	var c Company
	err := scanCompany(row, &c)
	return c, err
}

func (q *Queries) AddCompanyMember(ctx context.Context, companyID, userID int64, role, contactTitle string) (CompanyMember, error) {
	row := q.db.QueryRow(ctx, `
		INSERT INTO company_members (company_id, user_id, member_role, contact_title, status)
		VALUES ($1, $2, $3, $4, 'active')
		ON CONFLICT (company_id, user_id)
		DO UPDATE SET status = 'active', contact_title = EXCLUDED.contact_title
		RETURNING id, company_id, user_id, member_role, contact_title, status, created_at, updated_at`,
		companyID, userID, role, contactTitle,
	)
	var m CompanyMember
	err := row.Scan(&m.ID, &m.CompanyID, &m.UserID, &m.MemberRole, &m.ContactTitle, &m.Status, &m.CreatedAt, &m.UpdatedAt)
	return m, err
}

// GetActiveCompanyByUserID 供 RequireApprovedCompany() 与 /employer/company 使用
func (q *Queries) GetActiveCompanyByUserID(ctx context.Context, userID int64) (Company, error) {
	row := q.db.QueryRow(ctx, `
		SELECT c.id, c.owner_user_id, c.slug, c.name, c.legal_name, c.uscc,
		       c.business_license_url, c.website_url, c.wechat_mp_url, c.corporate_email, c.corporate_email_verified,
		       c.contact_name, c.contact_title, c.is_overseas_entity, c.is_outsourcing_agency,
		       c.verify_status, c.reject_reason, c.reviewed_by, c.reviewed_at, c.trust_score,
		       c.logo_url, c.description, c.company_size, c.industry, c.headquarters,
		       c.profile_extra, c.created_at, c.updated_at
		FROM company_members m
		JOIN companies c ON c.id = m.company_id
		WHERE m.user_id = $1 AND m.status = 'active'
		ORDER BY m.id ASC
		LIMIT 1`, userID)
	var c Company
	err := scanCompany(row, &c)
	return c, err
}

func (q *Queries) ListCompaniesForReview(ctx context.Context, status *string, limit, offset int32) ([]Company, error) {
	rows, err := q.db.Query(ctx, `
		SELECT `+companySelectCols+`
		FROM companies
		WHERE ($1::text IS NULL OR verify_status = $1::text)
		ORDER BY CASE WHEN verify_status = 'pending' THEN 0 ELSE 1 END, created_at ASC
		LIMIT $2 OFFSET $3`, status, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Company{}
	for rows.Next() {
		var c Company
		if err := scanCompany(rows, &c); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (q *Queries) UpdateCompanyReviewStatus(ctx context.Context, companyID int64, status, rejectReason string, reviewerID int64, trustScore int16, isOutsourcing bool) (Company, error) {
	row := q.db.QueryRow(ctx, `
		UPDATE companies
		SET verify_status = $2,
		    reject_reason = $3,
		    reviewed_by = $4,
		    reviewed_at = NOW(),
		    trust_score = $5,
		    is_outsourcing_agency = $6
		WHERE id = $1
		RETURNING `+companySelectCols,
		companyID, status, rejectReason, reviewerID, trustScore, isOutsourcing,
	)
	var c Company
	err := scanCompany(row, &c)
	return c, err
}

// CascadeCloseCompanyJobs 封禁企业时级联下架所有已发布与待审核岗位，返回受影响 slug 列表用于失效缓存
func (q *Queries) CascadeCloseCompanyJobs(ctx context.Context, companyID int64) ([]string, error) {
	rows, err := q.db.Query(ctx, `
		UPDATE jobs
		SET status = 'closed',
		    close_reason = 'company_suspended',
		    closed_at = NOW()
		WHERE company_id = $1
		  AND status IN ('published', 'pending_review')
		RETURNING slug`, companyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	slugs := []string{}
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			return nil, err
		}
		slugs = append(slugs, s)
	}
	return slugs, rows.Err()
}

// ==================== Employer Jobs & Moderation ====================

const jobFullSelectCols = `
	id, company_id, posted_by_user_id, slug, title, category, work_mode, source_type,
	salary_min, salary_max, salary_currency, salary_period,
	social_security_type, english_level, is_outsourcing,
	tags, location_hint, experience_hint, summary, description_md,
	apply_type, apply_target, extra, status, reject_reason, close_reason,
	reviewed_by, reviewed_at, submitted_at, is_featured, featured_until,
	risk_flag_count, verified_real_count, review_note,
	published_at, expires_at, closed_at, created_at, updated_at`

func scanJobFull(row interface{ Scan(...any) error }, i *Job) error {
	err := row.Scan(
		&i.ID, &i.CompanyID, &i.PostedByUserID, &i.Slug, &i.Title, &i.Category, &i.WorkMode, &i.SourceType,
		&i.SalaryMin, &i.SalaryMax, &i.SalaryCurrency, &i.SalaryPeriod,
		&i.SocialSecurityType, &i.EnglishLevel, &i.IsOutsourcing,
		&i.Tags, &i.LocationHint, &i.ExperienceHint, &i.Summary, &i.DescriptionMd,
		&i.ApplyType, &i.ApplyTarget, &i.Extra, &i.Status, &i.RejectReason, &i.CloseReason,
		&i.ReviewedBy, &i.ReviewedAt, &i.SubmittedAt, &i.IsFeatured, &i.FeaturedUntil,
		&i.RiskFlagCount, &i.VerifiedRealCount, &i.ReviewNote,
		&i.PublishedAt, &i.ExpiresAt, &i.ClosedAt, &i.CreatedAt, &i.UpdatedAt,
	)
	if i.Tags == nil {
		i.Tags = []string{}
	}
	return err
}

func (q *Queries) ListJobsByCompany(ctx context.Context, companyID int64, limit, offset int32) ([]Job, error) {
	rows, err := q.db.Query(ctx, `
		SELECT `+jobFullSelectCols+`
		FROM jobs
		WHERE company_id = $1
		ORDER BY updated_at DESC, id DESC
		LIMIT $2 OFFSET $3`, companyID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Job{}
	for rows.Next() {
		var j Job
		if err := scanJobFull(rows, &j); err != nil {
			return nil, err
		}
		out = append(out, j)
	}
	return out, rows.Err()
}

func (q *Queries) GetJobFullByID(ctx context.Context, id int64) (Job, error) {
	row := q.db.QueryRow(ctx, `SELECT `+jobFullSelectCols+` FROM jobs WHERE id = $1 LIMIT 1`, id)
	var j Job
	err := scanJobFull(row, &j)
	return j, err
}

type UpdateEmployerJobParams struct {
	ID                 int64
	CompanyID          int64
	Title              string
	Category           string
	WorkMode           string
	SalaryMin          int32
	SalaryMax          int32
	SalaryCurrency     string
	SalaryPeriod       string
	SocialSecurityType string
	EnglishLevel       string
	IsOutsourcing      bool
	Tags               []string
	LocationHint       string
	ExperienceHint     string
	Summary            string
	DescriptionMd      string
	ApplyType          string
	ApplyTarget        string
	Extra              []byte
	NextStatus         string
	SubmittedAt        *time.Time
}

func (q *Queries) UpdateEmployerJob(ctx context.Context, arg UpdateEmployerJobParams) (Job, error) {
	extra := arg.Extra
	if len(extra) == 0 {
		extra = []byte("{}")
	}
	row := q.db.QueryRow(ctx, `
		UPDATE jobs
		SET title = $3,
		    category = $4,
		    work_mode = $5,
		    salary_min = $6,
		    salary_max = $7,
		    salary_currency = $8,
		    salary_period = $9,
		    social_security_type = $10,
		    english_level = $11,
		    is_outsourcing = $12,
		    tags = $13,
		    location_hint = $14,
		    experience_hint = $15,
		    summary = $16,
		    description_md = $17,
		    apply_type = $18,
		    apply_target = $19,
		    extra = $20,
		    status = $21,
		    reject_reason = CASE WHEN $21 = 'pending_review' THEN '' ELSE reject_reason END,
		    submitted_at = COALESCE($22, submitted_at)
		WHERE id = $1 AND company_id = $2
		RETURNING `+jobFullSelectCols,
		arg.ID, arg.CompanyID, arg.Title, arg.Category, arg.WorkMode,
		arg.SalaryMin, arg.SalaryMax, arg.SalaryCurrency, arg.SalaryPeriod,
		arg.SocialSecurityType, arg.EnglishLevel, arg.IsOutsourcing,
		nonNilSlice(arg.Tags), arg.LocationHint, arg.ExperienceHint, arg.Summary, arg.DescriptionMd,
		arg.ApplyType, arg.ApplyTarget, extra, arg.NextStatus, arg.SubmittedAt,
	)
	var j Job
	err := scanJobFull(row, &j)
	return j, err
}

func (q *Queries) SubmitJobForReview(ctx context.Context, jobID, companyID int64) (Job, error) {
	row := q.db.QueryRow(ctx, `
		UPDATE jobs
		SET status = 'pending_review',
		    reject_reason = '',
		    submitted_at = NOW()
		WHERE id = $1 AND company_id = $2 AND status IN ('draft', 'rejected')
		RETURNING `+jobFullSelectCols, jobID, companyID)
	var j Job
	err := scanJobFull(row, &j)
	return j, err
}

func (q *Queries) CloseEmployerJob(ctx context.Context, jobID, companyID int64) (Job, error) {
	row := q.db.QueryRow(ctx, `
		UPDATE jobs
		SET status = 'closed',
		    close_reason = 'manual',
		    closed_at = NOW()
		WHERE id = $1 AND company_id = $2 AND status <> 'closed'
		RETURNING `+jobFullSelectCols, jobID, companyID)
	var j Job
	err := scanJobFull(row, &j)
	return j, err
}

type JobReviewQueueRow struct {
	ID                  int64     `json:"id"`
	CompanyID           int64     `json:"company_id"`
	Slug                string    `json:"slug"`
	Title               string    `json:"title"`
	Category            string    `json:"category"`
	WorkMode            string    `json:"work_mode"`
	SalaryMin           int32     `json:"salary_min"`
	SalaryMax           int32     `json:"salary_max"`
	SalaryCurrency      string    `json:"salary_currency"`
	SalaryPeriod        string    `json:"salary_period"`
	SocialSecurityType  string    `json:"social_security_type"`
	EnglishLevel        string    `json:"english_level"`
	IsOutsourcing       bool      `json:"is_outsourcing"`
	ApplyType           string    `json:"apply_type"`
	ApplyTarget         string    `json:"apply_target"`
	Summary             string    `json:"summary"`
	DescriptionMd       string    `json:"description_md"`
	Status              string    `json:"status"`
	RejectReason        string    `json:"reject_reason"`
	CreatedAt           time.Time `json:"created_at"`
	CompanyName         string    `json:"company_name"`
	CompanyVerifyStatus string    `json:"company_verify_status"`
}

func (q *Queries) ListJobsForReview(ctx context.Context, status *string, limit, offset int32) ([]JobReviewQueueRow, error) {
	rows, err := q.db.Query(ctx, `
		SELECT j.id, j.company_id, j.slug, j.title, j.category, j.work_mode,
		       j.salary_min, j.salary_max, j.salary_currency, j.salary_period,
		       j.social_security_type, j.english_level, j.is_outsourcing,
		       j.apply_type, j.apply_target, j.summary, j.description_md,
		       j.status, j.reject_reason, j.created_at,
		       c.name, c.verify_status
		FROM jobs j
		JOIN companies c ON c.id = j.company_id
		WHERE ($1::text IS NULL OR j.status = $1::text)
		ORDER BY CASE WHEN j.status = 'pending_review' THEN 0 ELSE 1 END, j.created_at ASC
		LIMIT $2 OFFSET $3`, status, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []JobReviewQueueRow{}
	for rows.Next() {
		var r JobReviewQueueRow
		if err := rows.Scan(
			&r.ID, &r.CompanyID, &r.Slug, &r.Title, &r.Category, &r.WorkMode,
			&r.SalaryMin, &r.SalaryMax, &r.SalaryCurrency, &r.SalaryPeriod,
			&r.SocialSecurityType, &r.EnglishLevel, &r.IsOutsourcing,
			&r.ApplyType, &r.ApplyTarget, &r.Summary, &r.DescriptionMd,
			&r.Status, &r.RejectReason, &r.CreatedAt,
			&r.CompanyName, &r.CompanyVerifyStatus,
		); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (q *Queries) ModerateJob(ctx context.Context, jobID int64, status, rejectReason string, reviewerID int64) (Job, error) {
	row := q.db.QueryRow(ctx, `
		UPDATE jobs
		SET status = $2,
		    reject_reason = $3,
		    review_note = $3,
		    reviewed_by = $4,
		    reviewed_at = NOW(),
		    published_at = CASE WHEN $2 = 'published' AND published_at IS NULL THEN NOW() ELSE published_at END,
		    expires_at = CASE WHEN $2 = 'published' AND expires_at IS NULL THEN NOW() + INTERVAL '45 days' ELSE expires_at END
		WHERE id = $1
		RETURNING `+jobFullSelectCols, jobID, status, rejectReason, reviewerID)
	var j Job
	err := scanJobFull(row, &j)
	return j, err
}

// ==================== Audit Logs ====================

type InsertAuditLogParams struct {
	OperatorID int64
	TargetType string
	TargetID   int64
	Action     string
	FromStatus string
	ToStatus   string
	Reason     string
	Metadata   []byte
}

func (q *Queries) InsertAuditLog(ctx context.Context, arg InsertAuditLogParams) (AuditLog, error) {
	meta := arg.Metadata
	if len(meta) == 0 {
		meta = []byte("{}")
	}
	row := q.db.QueryRow(ctx, `
		INSERT INTO audit_logs (operator_id, target_type, target_id, action, from_status, to_status, reason, metadata)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, operator_id, target_type, target_id, action, from_status, to_status, reason, metadata, created_at`,
		arg.OperatorID, arg.TargetType, arg.TargetID, arg.Action, arg.FromStatus, arg.ToStatus, arg.Reason, meta,
	)
	var a AuditLog
	err := row.Scan(&a.ID, &a.OperatorID, &a.TargetType, &a.TargetID, &a.Action, &a.FromStatus, &a.ToStatus, &a.Reason, &a.Metadata, &a.CreatedAt)
	return a, err
}

func (q *Queries) ListAuditLogs(ctx context.Context, targetType *string, limit, offset int32) ([]AuditLog, error) {
	rows, err := q.db.Query(ctx, `
		SELECT a.id, a.operator_id, u.display_name, a.target_type, a.target_id,
		       a.action, a.from_status, a.to_status, a.reason, a.metadata, a.created_at
		FROM audit_logs a
		JOIN users u ON u.id = a.operator_id
		WHERE ($1::text IS NULL OR a.target_type = $1::text)
		ORDER BY a.created_at DESC
		LIMIT $2 OFFSET $3`, targetType, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []AuditLog{}
	for rows.Next() {
		var a AuditLog
		if err := rows.Scan(
			&a.ID, &a.OperatorID, &a.OperatorName, &a.TargetType, &a.TargetID,
			&a.Action, &a.FromStatus, &a.ToStatus, &a.Reason, &a.Metadata, &a.CreatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}
