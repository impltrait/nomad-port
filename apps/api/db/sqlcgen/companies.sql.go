package sqlcgen

import "context"

const createCompany = `
INSERT INTO companies (
    owner_user_id, slug, name, legal_name, uscc,
    is_overseas_entity, is_outsourcing_agency, verify_status, trust_score,
    website_url, logo_url, description, company_size, industry, headquarters, profile_extra
) VALUES (
    $1, $2, $3, $4, $5,
    $6, $7, 'pending', 60,
    $8, $9, $10, $11, $12, $13, $14
)
RETURNING id, owner_user_id, slug, name, legal_name, uscc,
          is_overseas_entity, is_outsourcing_agency, verify_status, trust_score,
          website_url, logo_url, description, company_size, industry, headquarters,
          profile_extra, created_at, updated_at
`

type CreateCompanyParams struct {
	OwnerUserID         *int64
	Slug                string
	Name                string
	LegalName           string
	Uscc                *string
	IsOverseasEntity    bool
	IsOutsourcingAgency bool
	WebsiteUrl          string
	LogoUrl             string
	Description         string
	CompanySize         string
	Industry            string
	Headquarters        string
	ProfileExtra        []byte
}

func (q *Queries) CreateCompany(ctx context.Context, arg CreateCompanyParams) (Company, error) {
	extra := arg.ProfileExtra
	if len(extra) == 0 {
		extra = []byte("{}")
	}
	row := q.db.QueryRow(ctx, createCompany,
		arg.OwnerUserID, arg.Slug, arg.Name, arg.LegalName, arg.Uscc,
		arg.IsOverseasEntity, arg.IsOutsourcingAgency,
		arg.WebsiteUrl, arg.LogoUrl, arg.Description, arg.CompanySize, arg.Industry, arg.Headquarters, extra,
	)
	var i Company
	err := row.Scan(
		&i.ID, &i.OwnerUserID, &i.Slug, &i.Name, &i.LegalName, &i.Uscc,
		&i.IsOverseasEntity, &i.IsOutsourcingAgency, &i.VerifyStatus, &i.TrustScore,
		&i.WebsiteUrl, &i.LogoUrl, &i.Description, &i.CompanySize, &i.Industry, &i.Headquarters,
		&i.ProfileExtra, &i.CreatedAt, &i.UpdatedAt,
	)
	return i, err
}

const getCompanyByID = `
SELECT id, owner_user_id, slug, name, legal_name, uscc,
       is_overseas_entity, is_outsourcing_agency, verify_status, trust_score,
       website_url, logo_url, description, company_size, industry, headquarters,
       profile_extra, created_at, updated_at
FROM companies
WHERE id = $1
LIMIT 1
`

func (q *Queries) GetCompanyByID(ctx context.Context, id int64) (Company, error) {
	row := q.db.QueryRow(ctx, getCompanyByID, id)
	var i Company
	err := row.Scan(
		&i.ID, &i.OwnerUserID, &i.Slug, &i.Name, &i.LegalName, &i.Uscc,
		&i.IsOverseasEntity, &i.IsOutsourcingAgency, &i.VerifyStatus, &i.TrustScore,
		&i.WebsiteUrl, &i.LogoUrl, &i.Description, &i.CompanySize, &i.Industry, &i.Headquarters,
		&i.ProfileExtra, &i.CreatedAt, &i.UpdatedAt,
	)
	return i, err
}

const getCompanyBySlug = `
SELECT id, owner_user_id, slug, name, legal_name, uscc,
       is_overseas_entity, is_outsourcing_agency, verify_status, trust_score,
       website_url, logo_url, description, company_size, industry, headquarters,
       profile_extra, created_at, updated_at
FROM companies
WHERE slug = $1
LIMIT 1
`

func (q *Queries) GetCompanyBySlug(ctx context.Context, slug string) (Company, error) {
	row := q.db.QueryRow(ctx, getCompanyBySlug, slug)
	var i Company
	err := row.Scan(
		&i.ID, &i.OwnerUserID, &i.Slug, &i.Name, &i.LegalName, &i.Uscc,
		&i.IsOverseasEntity, &i.IsOutsourcingAgency, &i.VerifyStatus, &i.TrustScore,
		&i.WebsiteUrl, &i.LogoUrl, &i.Description, &i.CompanySize, &i.Industry, &i.Headquarters,
		&i.ProfileExtra, &i.CreatedAt, &i.UpdatedAt,
	)
	return i, err
}

type ListCompaniesParams struct {
	Limit        int32
	Offset       int32
	VerifyStatus *string
	Query        *string
}

type ListCompaniesRow struct {
	Company
	OpenJobsCount int64 `json:"open_jobs_count"`
}

const listCompanies = `
SELECT c.id, c.owner_user_id, c.slug, c.name, c.legal_name, c.uscc,
       c.is_overseas_entity, c.is_outsourcing_agency, c.verify_status, c.trust_score,
       c.website_url, c.logo_url, c.description, c.company_size, c.industry, c.headquarters,
       c.profile_extra, c.created_at, c.updated_at,
       (SELECT COUNT(*) FROM jobs j WHERE j.company_id = c.id AND j.status = 'published')::bigint AS open_jobs_count
FROM companies c
WHERE ($3::text IS NULL OR c.verify_status = $3::text)
  AND ($4::text IS NULL OR c.name ILIKE '%' || $4::text || '%')
ORDER BY c.trust_score DESC, c.id DESC
LIMIT $1 OFFSET $2
`

func (q *Queries) ListCompanies(ctx context.Context, arg ListCompaniesParams) ([]ListCompaniesRow, error) {
	rows, err := q.db.Query(ctx, listCompanies, arg.Limit, arg.Offset, arg.VerifyStatus, arg.Query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []ListCompaniesRow{}
	for rows.Next() {
		var i ListCompaniesRow
		if err := rows.Scan(
			&i.ID, &i.OwnerUserID, &i.Slug, &i.Name, &i.LegalName, &i.Uscc,
			&i.IsOverseasEntity, &i.IsOutsourcingAgency, &i.VerifyStatus, &i.TrustScore,
			&i.WebsiteUrl, &i.LogoUrl, &i.Description, &i.CompanySize, &i.Industry, &i.Headquarters,
			&i.ProfileExtra, &i.CreatedAt, &i.UpdatedAt, &i.OpenJobsCount,
		); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	return items, rows.Err()
}

const listPendingCompanies = `
SELECT id, owner_user_id, slug, name, legal_name, uscc,
       is_overseas_entity, is_outsourcing_agency, verify_status, trust_score,
       website_url, logo_url, description, company_size, industry, headquarters,
       profile_extra, created_at, updated_at
FROM companies
WHERE verify_status = 'pending'
ORDER BY created_at ASC
LIMIT $1 OFFSET $2
`

func (q *Queries) ListPendingCompanies(ctx context.Context, limit, offset int32) ([]Company, error) {
	rows, err := q.db.Query(ctx, listPendingCompanies, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []Company{}
	for rows.Next() {
		var i Company
		if err := rows.Scan(
			&i.ID, &i.OwnerUserID, &i.Slug, &i.Name, &i.LegalName, &i.Uscc,
			&i.IsOverseasEntity, &i.IsOutsourcingAgency, &i.VerifyStatus, &i.TrustScore,
			&i.WebsiteUrl, &i.LogoUrl, &i.Description, &i.CompanySize, &i.Industry, &i.Headquarters,
			&i.ProfileExtra, &i.CreatedAt, &i.UpdatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	return items, rows.Err()
}

const updateCompanyVerification = `
UPDATE companies
SET verify_status = $2,
    is_outsourcing_agency = $3,
    trust_score = $4
WHERE id = $1
RETURNING id, owner_user_id, slug, name, legal_name, uscc,
          is_overseas_entity, is_outsourcing_agency, verify_status, trust_score,
          website_url, logo_url, description, company_size, industry, headquarters,
          profile_extra, created_at, updated_at
`

type UpdateCompanyVerificationParams struct {
	ID                  int64
	VerifyStatus        string
	IsOutsourcingAgency bool
	TrustScore          int16
}

func (q *Queries) UpdateCompanyVerification(ctx context.Context, arg UpdateCompanyVerificationParams) (Company, error) {
	row := q.db.QueryRow(ctx, updateCompanyVerification, arg.ID, arg.VerifyStatus, arg.IsOutsourcingAgency, arg.TrustScore)
	var i Company
	err := row.Scan(
		&i.ID, &i.OwnerUserID, &i.Slug, &i.Name, &i.LegalName, &i.Uscc,
		&i.IsOverseasEntity, &i.IsOutsourcingAgency, &i.VerifyStatus, &i.TrustScore,
		&i.WebsiteUrl, &i.LogoUrl, &i.Description, &i.CompanySize, &i.Industry, &i.Headquarters,
		&i.ProfileExtra, &i.CreatedAt, &i.UpdatedAt,
	)
	return i, err
}

const updateCompanyTrustScore = `
UPDATE companies
SET trust_score = $2
WHERE id = $1
`

func (q *Queries) UpdateCompanyTrustScore(ctx context.Context, id int64, trustScore int16) error {
	_, err := q.db.Exec(ctx, updateCompanyTrustScore, id, trustScore)
	return err
}
