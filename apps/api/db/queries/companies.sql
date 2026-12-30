-- name: CreateCompany :one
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
          profile_extra, created_at, updated_at;

-- name: GetCompanyByID :one
SELECT id, owner_user_id, slug, name, legal_name, uscc,
       is_overseas_entity, is_outsourcing_agency, verify_status, trust_score,
       website_url, logo_url, description, company_size, industry, headquarters,
       profile_extra, created_at, updated_at
FROM companies
WHERE id = $1
LIMIT 1;

-- name: GetCompanyBySlug :one
SELECT id, owner_user_id, slug, name, legal_name, uscc,
       is_overseas_entity, is_outsourcing_agency, verify_status, trust_score,
       website_url, logo_url, description, company_size, industry, headquarters,
       profile_extra, created_at, updated_at
FROM companies
WHERE slug = $1
LIMIT 1;

-- name: ListCompanies :many
SELECT c.id, c.slug, c.name, c.legal_name, c.uscc,
       c.is_overseas_entity, c.is_outsourcing_agency, c.verify_status, c.trust_score,
       c.website_url, c.logo_url, c.description, c.company_size, c.industry, c.headquarters,
       c.profile_extra, c.created_at, c.updated_at,
       (SELECT COUNT(*) FROM jobs j WHERE j.company_id = c.id AND j.status = 'published')::bigint AS open_jobs_count
FROM companies c
WHERE (sqlc.narg('verify_status')::text IS NULL OR c.verify_status = sqlc.narg('verify_status')::text)
  AND (sqlc.narg('q')::text IS NULL OR c.name ILIKE '%' || sqlc.narg('q')::text || '%')
ORDER BY c.trust_score DESC, c.id DESC
LIMIT $1 OFFSET $2;

-- name: ListPendingCompanies :many
SELECT id, owner_user_id, slug, name, legal_name, uscc,
       is_overseas_entity, is_outsourcing_agency, verify_status, trust_score,
       website_url, logo_url, description, company_size, industry, headquarters,
       profile_extra, created_at, updated_at
FROM companies
WHERE verify_status = 'pending'
ORDER BY created_at ASC
LIMIT $1 OFFSET $2;

-- name: UpdateCompanyVerification :one
UPDATE companies
SET verify_status = $2,
    is_outsourcing_agency = $3,
    trust_score = $4
WHERE id = $1
RETURNING id, owner_user_id, slug, name, legal_name, uscc,
          is_overseas_entity, is_outsourcing_agency, verify_status, trust_score,
          website_url, logo_url, description, company_size, industry, headquarters,
          profile_extra, created_at, updated_at;

-- name: UpdateCompanyTrustScore :exec
UPDATE companies
SET trust_score = $2
WHERE id = $1;
