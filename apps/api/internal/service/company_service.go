package service

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/nomad-port/api/db/sqlcgen"
	"github.com/nomad-port/api/internal/domain"
	"github.com/nomad-port/api/internal/platform/cache"
	"github.com/nomad-port/api/internal/repository"
)

type CompanyService struct {
	companies *repository.CompanyRepository
	jobs      *repository.JobRepository
	cache     *cache.MultiLevel
}

func NewCompanyService(companies *repository.CompanyRepository, jobs *repository.JobRepository, cache *cache.MultiLevel) *CompanyService {
	return &CompanyService{
		companies: companies,
		jobs:      jobs,
		cache:     cache,
	}
}

type CreateCompanyInput struct {
	Name                string         `json:"name"`
	LegalName           string         `json:"legal_name"`
	USCC                string         `json:"uscc"`
	IsOverseasEntity    bool           `json:"is_overseas_entity"`
	IsOutsourcingAgency bool           `json:"is_outsourcing_agency"`
	WebsiteURL          string         `json:"website_url"`
	Description         string         `json:"description"`
	CompanySize         string         `json:"company_size"`
	Industry            string         `json:"industry"`
	Headquarters        string         `json:"headquarters"`
	ProfileExtra        map[string]any `json:"profile_extra"`
}

func (s *CompanyService) Create(ctx context.Context, ownerID int64, in CreateCompanyInput) (sqlcgen.Company, error) {
	name := strings.TrimSpace(in.Name)
	if len(name) < 2 {
		return sqlcgen.Company{}, domain.NewAppError(http.StatusBadRequest, "INVALID_NAME", "企业名称至少 2 个字符")
	}
	var usccPtr *string
	if raw := strings.ToUpper(strings.TrimSpace(in.USCC)); raw != "" {
		if !in.IsOverseasEntity && !domain.IsValidUSCC(raw) {
			return sqlcgen.Company{}, domain.NewAppError(http.StatusBadRequest, "INVALID_USCC", "统一社会信用代码格式不正确（18位）")
		}
		usccPtr = &raw
	} else if !in.IsOverseasEntity {
		return sqlcgen.Company{}, domain.NewAppError(http.StatusBadRequest, "USCC_REQUIRED", "国内企业请填写 18 位统一社会信用代码用于工商核验")
	}

	if in.WebsiteURL != "" && !domain.IsValidHTTPURL(in.WebsiteURL) {
		return sqlcgen.Company{}, domain.NewAppError(http.StatusBadRequest, "INVALID_URL", "官网链接需以 http:// 或 https:// 开头")
	}

	extraBytes := []byte("{}")
	if len(in.ProfileExtra) > 0 {
		if b, err := json.Marshal(in.ProfileExtra); err == nil {
			extraBytes = b
		}
	}

	company, err := s.companies.Create(ctx, sqlcgen.CreateCompanyParams{
		OwnerUserID:         &ownerID,
		Slug:                domain.MakeSlug("co", name),
		Name:                name,
		LegalName:           strings.TrimSpace(in.LegalName),
		Uscc:                usccPtr,
		IsOverseasEntity:    in.IsOverseasEntity,
		IsOutsourcingAgency: in.IsOutsourcingAgency,
		WebsiteUrl:          strings.TrimSpace(in.WebsiteURL),
		Description:         strings.TrimSpace(in.Description),
		CompanySize:         strings.TrimSpace(in.CompanySize),
		Industry:            strings.TrimSpace(in.Industry),
		Headquarters:        strings.TrimSpace(in.Headquarters),
		ProfileExtra:        extraBytes,
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return sqlcgen.Company{}, domain.NewAppError(http.StatusConflict, "COMPANY_EXISTS", "该企业统一社会信用代码已登记")
		}
		return sqlcgen.Company{}, err
	}
	return company, nil
}

func (s *CompanyService) List(ctx context.Context, verifyStatus, q string, page, pageSize int) ([]sqlcgen.ListCompaniesRow, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 50 {
		pageSize = 20
	}
	var vsPtr, qPtr *string
	if verifyStatus != "" {
		vsPtr = &verifyStatus
	} else {
		approved := domain.CompanyStatusApproved
		vsPtr = &approved
	}
	if trimmed := strings.TrimSpace(q); trimmed != "" {
		qPtr = &trimmed
	}
	return s.companies.List(ctx, sqlcgen.ListCompaniesParams{
		Limit:        int32(pageSize),
		Offset:       int32((page - 1) * pageSize),
		VerifyStatus: vsPtr,
		Query:        qPtr,
	})
}

type CompanyDetail struct {
	Company sqlcgen.Company          `json:"company"`
	Jobs    []sqlcgen.JobListItemRow `json:"jobs"`
}

func (s *CompanyService) GetBySlug(ctx context.Context, slug string) (*CompanyDetail, error) {
	company, err := s.companies.GetBySlug(ctx, slug)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	cid := company.ID
	jobs, err := s.jobs.ListPublished(ctx, sqlcgen.ListPublishedJobsParams{
		Limit:     50,
		Offset:    0,
		CompanyID: &cid,
	})
	if err != nil {
		return nil, err
	}
	return &CompanyDetail{Company: company, Jobs: jobs}, nil
}
