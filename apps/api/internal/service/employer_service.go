package service

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/nomad-port/api/db/sqlcgen"
	"github.com/nomad-port/api/internal/domain"
	"github.com/nomad-port/api/internal/platform/cache"
	"github.com/nomad-port/api/internal/platform/queue"
	"github.com/nomad-port/api/internal/repository"
)

type EmployerService struct {
	employer *repository.EmployerRepository
	cache    *cache.MultiLevel
	enqueuer *queue.Enqueuer
}

func NewEmployerService(
	employer *repository.EmployerRepository,
	cache *cache.MultiLevel,
	enqueuer *queue.Enqueuer,
) *EmployerService {
	return &EmployerService{
		employer: employer,
		cache:    cache,
		enqueuer: enqueuer,
	}
}

type CompanyKYBInput struct {
	Name                string         `json:"name"`
	LegalName           string         `json:"legal_name"`
	USCC                string         `json:"uscc"`
	BusinessLicenseURL  string         `json:"business_license_url"`
	WebsiteURL          string         `json:"website_url"`
	WechatMPURL         string         `json:"wechat_mp_url"`
	CorporateEmail      string         `json:"corporate_email"`
	ContactName         string         `json:"contact_name"`
	ContactTitle        string         `json:"contact_title"`
	IsOverseasEntity    bool           `json:"is_overseas_entity"`
	IsOutsourcingAgency bool           `json:"is_outsourcing_agency"`
	Description         string         `json:"description"`
	CompanySize         string         `json:"company_size"`
	Industry            string         `json:"industry"`
	Headquarters        string         `json:"headquarters"`
	ProfileExtra        map[string]any `json:"profile_extra"`
}

func (s *EmployerService) GetMyCompany(ctx context.Context, userID int64) (*sqlcgen.Company, error) {
	c, err := s.employer.GetActiveCompanyByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &c, nil
}

func (s *EmployerService) SubmitCompanyKYB(ctx context.Context, userID int64, in CompanyKYBInput) (sqlcgen.Company, error) {
	if existing, err := s.employer.GetActiveCompanyByUserID(ctx, userID); err == nil && existing.ID > 0 {
		return sqlcgen.Company{}, domain.NewAppError(http.StatusConflict, "COMPANY_ALREADY_BOUND", "您已绑定企业主体，请直接更新资料")
	}

	params, err := validateAndBuildKYBParams(userID, in)
	if err != nil {
		return sqlcgen.Company{}, err
	}
	if params.Uscc != nil && *params.Uscc != "" {
		if blocked, bErr := s.employer.IsUSCCBlacklisted(ctx, *params.Uscc); bErr == nil && blocked {
			return sqlcgen.Company{}, domain.NewAppError(http.StatusForbidden, "USCC_BLACKLISTED", "该统一社会信用代码已被平台风控拉黑，禁止重新入驻")
		}
	}
	params.Slug = domain.MakeSlug("co", params.Name)

	company, err := s.employer.CreateCompanyWithOwnerTx(ctx, params)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return sqlcgen.Company{}, domain.NewAppError(http.StatusConflict, "USCC_EXISTS", "该统一社会信用代码已被其他账号登记认证")
		}
		return sqlcgen.Company{}, err
	}
	return company, nil
}

func (s *EmployerService) UpdateCompanyKYB(ctx context.Context, userID int64, in CompanyKYBInput) (sqlcgen.Company, error) {
	existing, err := s.employer.GetActiveCompanyByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return sqlcgen.Company{}, domain.NewAppError(http.StatusNotFound, "COMPANY_NOT_BOUND", "请先提交企业认证资料")
		}
		return sqlcgen.Company{}, err
	}
	if existing.VerifyStatus == domain.CompanyStatusSuspended {
		return sqlcgen.Company{}, domain.NewAppError(http.StatusForbidden, "COMPANY_SUSPENDED", "该企业已被平台封禁，无法自助修改或重新提交，请联系平台客服申诉")
	}

	params, err := validateAndBuildKYBParams(userID, in)
	if err != nil {
		return sqlcgen.Company{}, err
	}

	nextStatus := existing.VerifyStatus
	if existing.VerifyStatus == domain.CompanyStatusRejected {
		nextStatus = domain.CompanyStatusPending
	} else if existing.VerifyStatus == domain.CompanyStatusApproved {
		oldUSCC := ""
		if existing.Uscc != nil {
			oldUSCC = *existing.Uscc
		}
		newUSCC := ""
		if params.Uscc != nil {
			newUSCC = *params.Uscc
		}
		if existing.LegalName != params.LegalName || oldUSCC != newUSCC || existing.BusinessLicenseUrl != params.BusinessLicenseUrl {
			nextStatus = domain.CompanyStatusPending
		}
	}

	updated, err := s.employer.UpdateCompanyKYB(ctx, existing.ID, params, nextStatus)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return sqlcgen.Company{}, domain.NewAppError(http.StatusConflict, "USCC_EXISTS", "该统一社会信用代码已被占用")
		}
		return sqlcgen.Company{}, err
	}
	return updated, nil
}

func validateAndBuildKYBParams(userID int64, in CompanyKYBInput) (sqlcgen.SubmitCompanyKYBParams, error) {
	name := strings.TrimSpace(in.Name)
	legalName := strings.TrimSpace(in.LegalName)
	if len(name) < 2 {
		return sqlcgen.SubmitCompanyKYBParams{}, domain.NewAppError(http.StatusBadRequest, "INVALID_NAME", "品牌/简称至少 2 个字符")
	}
	if len(legalName) < 2 {
		return sqlcgen.SubmitCompanyKYBParams{}, domain.NewAppError(http.StatusBadRequest, "INVALID_LEGAL_NAME", "请填写工商注册企业全称")
	}

	var usccPtr *string
	rawUSCC := strings.ToUpper(strings.TrimSpace(in.USCC))
	if !in.IsOverseasEntity {
		if rawUSCC == "" || !domain.IsValidUSCC(rawUSCC) {
			return sqlcgen.SubmitCompanyKYBParams{}, domain.NewAppError(http.StatusBadRequest, "INVALID_USCC", "国内企业必须填写正确的 18 位统一社会信用代码")
		}
		usccPtr = &rawUSCC
	} else if rawUSCC != "" {
		usccPtr = &rawUSCC
	}

	licenseURL := strings.TrimSpace(in.BusinessLicenseURL)
	if licenseURL == "" {
		return sqlcgen.SubmitCompanyKYBParams{}, domain.NewAppError(http.StatusBadRequest, "LICENSE_REQUIRED", "请上传营业执照图片或填写有效的执照图片链接")
	}
	if !strings.HasPrefix(licenseURL, "/uploads/") && !domain.IsValidHTTPURL(licenseURL) {
		return sqlcgen.SubmitCompanyKYBParams{}, domain.NewAppError(http.StatusBadRequest, "INVALID_LICENSE_URL", "营业执照图片地址格式无效")
	}

	if in.WebsiteURL != "" && !domain.IsValidHTTPURL(in.WebsiteURL) {
		return sqlcgen.SubmitCompanyKYBParams{}, domain.NewAppError(http.StatusBadRequest, "INVALID_WEBSITE", "官网链接需以 http:// 或 https:// 开头")
	}
	if in.WechatMPURL != "" && !domain.IsValidHTTPURL(in.WechatMPURL) {
		return sqlcgen.SubmitCompanyKYBParams{}, domain.NewAppError(http.StatusBadRequest, "INVALID_WECHAT_URL", "公众号/招聘主页链接需以 http:// 或 https:// 开头")
	}
	if in.CorporateEmail != "" && !domain.IsValidEmail(in.CorporateEmail) {
		return sqlcgen.SubmitCompanyKYBParams{}, domain.NewAppError(http.StatusBadRequest, "INVALID_CORP_EMAIL", "企业邮箱格式不正确")
	}
	if strings.TrimSpace(in.ContactName) == "" || strings.TrimSpace(in.ContactTitle) == "" {
		return sqlcgen.SubmitCompanyKYBParams{}, domain.NewAppError(http.StatusBadRequest, "CONTACT_REQUIRED", "请填写认证联系人姓名及职位")
	}

	extraBytes := []byte("{}")
	if len(in.ProfileExtra) > 0 {
		if b, err := json.Marshal(in.ProfileExtra); err == nil {
			extraBytes = b
		}
	}

	return sqlcgen.SubmitCompanyKYBParams{
		OwnerUserID:         userID,
		Name:                name,
		LegalName:           legalName,
		Uscc:                usccPtr,
		BusinessLicenseUrl:  licenseURL,
		WebsiteUrl:          strings.TrimSpace(in.WebsiteURL),
		WechatMpUrl:         strings.TrimSpace(in.WechatMPURL),
		CorporateEmail:      strings.ToLower(strings.TrimSpace(in.CorporateEmail)),
		ContactName:         strings.TrimSpace(in.ContactName),
		ContactTitle:        strings.TrimSpace(in.ContactTitle),
		IsOverseasEntity:    in.IsOverseasEntity,
		IsOutsourcingAgency: in.IsOutsourcingAgency,
		Description:         strings.TrimSpace(in.Description),
		CompanySize:         strings.TrimSpace(in.CompanySize),
		Industry:            strings.TrimSpace(in.Industry),
		Headquarters:        strings.TrimSpace(in.Headquarters),
		ProfileExtra:        extraBytes,
	}, nil
}

type EmployerJobInput struct {
	Title              string         `json:"title"`
	Category           string         `json:"category"`
	WorkMode           string         `json:"work_mode"`
	SalaryMin          int32          `json:"salary_min"`
	SalaryMax          int32          `json:"salary_max"`
	SalaryCurrency     string         `json:"salary_currency"`
	SalaryPeriod       string         `json:"salary_period"`
	SocialSecurityType string         `json:"social_security_type"`
	EnglishLevel       string         `json:"english_level"`
	IsOutsourcing      bool           `json:"is_outsourcing"`
	Tags               []string       `json:"tags"`
	LocationHint       string         `json:"location_hint"`
	ExperienceHint     string         `json:"experience_hint"`
	Summary            string         `json:"summary"`
	DescriptionMd      string         `json:"description_md"`
	ApplyType          string         `json:"apply_type"`
	ApplyTarget        string         `json:"apply_target"`
	Extra              map[string]any `json:"extra"`
	Action             string         `json:"action"`
}

func (s *EmployerService) ListCompanyJobs(ctx context.Context, companyID int64) ([]sqlcgen.Job, error) {
	return s.employer.ListCompanyJobs(ctx, companyID, 100, 0)
}

func (s *EmployerService) CreateJob(ctx context.Context, userID, companyID int64, in EmployerJobInput) (sqlcgen.Job, error) {
	if err := validateCreateJobInput(CreateJobInput{
		CompanyID:          companyID,
		Title:              in.Title,
		Category:           in.Category,
		WorkMode:           in.WorkMode,
		SalaryMin:          in.SalaryMin,
		SalaryMax:          in.SalaryMax,
		SalaryCurrency:     in.SalaryCurrency,
		SalaryPeriod:       in.SalaryPeriod,
		SocialSecurityType: in.SocialSecurityType,
		EnglishLevel:       in.EnglishLevel,
		IsOutsourcing:      in.IsOutsourcing,
		DescriptionMd:      in.DescriptionMd,
		ApplyType:          in.ApplyType,
		ApplyTarget:        in.ApplyTarget,
	}); err != nil {
		return sqlcgen.Job{}, err
	}

	if hits := domain.DetectScamKeywords(in.Title, in.Summary, in.DescriptionMd, in.ApplyTarget); len(hits) > 0 {
		return sqlcgen.Job{}, domain.NewAppError(
			http.StatusBadRequest,
			"SCAM_CONTENT_BLOCKED",
			"岗位内容命中平台防骗风控敏感词（"+strings.Join(hits, "、")+"），禁止发布招转培、收费押金或伪远程信息",
		)
	}

	status := domain.JobStatusPendingReview
	if in.Action == "draft" {
		status = domain.JobStatusDraft
	}

	extraBytes := []byte("{}")
	if len(in.Extra) > 0 {
		if b, err := json.Marshal(in.Extra); err == nil {
			extraBytes = b
		}
	}
	locHint := strings.TrimSpace(in.LocationHint)
	if locHint == "" {
		locHint = "中国大陆全境可远程"
	}

	return s.employer.CreateJob(ctx, sqlcgen.CreateJobParams{
		CompanyID:          companyID,
		PostedByUserID:     &userID,
		Slug:               domain.MakeSlug("job", in.Title),
		Title:              strings.TrimSpace(in.Title),
		Category:           in.Category,
		WorkMode:           in.WorkMode,
		SourceType:         "curated_direct",
		SalaryMin:          in.SalaryMin,
		SalaryMax:          in.SalaryMax,
		SalaryCurrency:     in.SalaryCurrency,
		SalaryPeriod:       in.SalaryPeriod,
		SocialSecurityType: in.SocialSecurityType,
		EnglishLevel:       in.EnglishLevel,
		IsOutsourcing:      in.IsOutsourcing,
		Tags:               domain.NormalizeTags(in.Tags, 8),
		LocationHint:       locHint,
		ExperienceHint:     strings.TrimSpace(in.ExperienceHint),
		Summary:            strings.TrimSpace(in.Summary),
		DescriptionMd:      strings.TrimSpace(in.DescriptionMd),
		ApplyType:          in.ApplyType,
		ApplyTarget:        strings.TrimSpace(in.ApplyTarget),
		Extra:              extraBytes,
		Status:             status,
		IsFeatured:         false,
	})
}

func NeedsReModeration(existing sqlcgen.Job, in EmployerJobInput) bool {
	if existing.Status != domain.JobStatusPublished {
		return false
	}
	if strings.TrimSpace(in.Title) != existing.Title ||
		in.WorkMode != existing.WorkMode ||
		in.SalaryMin != existing.SalaryMin ||
		in.SalaryMax != existing.SalaryMax ||
		in.SalaryCurrency != existing.SalaryCurrency ||
		in.SalaryPeriod != existing.SalaryPeriod ||
		in.SocialSecurityType != existing.SocialSecurityType ||
		in.IsOutsourcing != existing.IsOutsourcing ||
		in.ApplyType != existing.ApplyType ||
		strings.TrimSpace(in.ApplyTarget) != existing.ApplyTarget {
		return true
	}
	return false
}

type UpdateJobResult struct {
	Job               sqlcgen.Job `json:"job"`
	TriggeredReReview bool        `json:"triggered_re_review"`
}

func (s *EmployerService) UpdateJob(ctx context.Context, companyID, jobID int64, in EmployerJobInput) (UpdateJobResult, error) {
	existing, err := s.employer.GetJobByID(ctx, jobID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return UpdateJobResult{}, domain.ErrNotFound
		}
		return UpdateJobResult{}, err
	}
	if existing.CompanyID != companyID {
		return UpdateJobResult{}, domain.ErrForbidden
	}

	if err := validateCreateJobInput(CreateJobInput{
		CompanyID:          companyID,
		Title:              in.Title,
		Category:           in.Category,
		WorkMode:           in.WorkMode,
		SalaryMin:          in.SalaryMin,
		SalaryMax:          in.SalaryMax,
		SalaryCurrency:     in.SalaryCurrency,
		SalaryPeriod:       in.SalaryPeriod,
		SocialSecurityType: in.SocialSecurityType,
		EnglishLevel:       in.EnglishLevel,
		IsOutsourcing:      in.IsOutsourcing,
		DescriptionMd:      in.DescriptionMd,
		ApplyType:          in.ApplyType,
		ApplyTarget:        in.ApplyTarget,
	}); err != nil {
		return UpdateJobResult{}, err
	}

	if hits := domain.DetectScamKeywords(in.Title, in.Summary, in.DescriptionMd, in.ApplyTarget); len(hits) > 0 {
		return UpdateJobResult{}, domain.NewAppError(
			http.StatusBadRequest,
			"SCAM_CONTENT_BLOCKED",
			"岗位内容命中平台防骗风控敏感词（"+strings.Join(hits, "、")+"），禁止发布招转培、收费押金或伪远程信息",
		)
	}

	nextStatus := existing.Status
	reReview := false
	var submittedAt *time.Time
	now := time.Now()

	if NeedsReModeration(existing, in) {
		nextStatus = domain.JobStatusPendingReview
		reReview = true
		submittedAt = &now
	} else if (existing.Status == domain.JobStatusDraft || existing.Status == domain.JobStatusRejected) && in.Action == "submit" {
		nextStatus = domain.JobStatusPendingReview
		submittedAt = &now
	}

	extraBytes := existing.Extra
	if len(in.Extra) > 0 {
		if b, err := json.Marshal(in.Extra); err == nil {
			extraBytes = b
		}
	}

	updated, err := s.employer.UpdateJob(ctx, sqlcgen.UpdateEmployerJobParams{
		ID:                 jobID,
		CompanyID:          companyID,
		Title:              strings.TrimSpace(in.Title),
		Category:           in.Category,
		WorkMode:           in.WorkMode,
		SalaryMin:          in.SalaryMin,
		SalaryMax:          in.SalaryMax,
		SalaryCurrency:     in.SalaryCurrency,
		SalaryPeriod:       in.SalaryPeriod,
		SocialSecurityType: in.SocialSecurityType,
		EnglishLevel:       in.EnglishLevel,
		IsOutsourcing:      in.IsOutsourcing,
		Tags:               domain.NormalizeTags(in.Tags, 8),
		LocationHint:       strings.TrimSpace(in.LocationHint),
		ExperienceHint:     strings.TrimSpace(in.ExperienceHint),
		Summary:            strings.TrimSpace(in.Summary),
		DescriptionMd:      strings.TrimSpace(in.DescriptionMd),
		ApplyType:          in.ApplyType,
		ApplyTarget:        strings.TrimSpace(in.ApplyTarget),
		Extra:              extraBytes,
		NextStatus:         nextStatus,
		SubmittedAt:        submittedAt,
	})
	if err != nil {
		return UpdateJobResult{}, err
	}

	if existing.Status == domain.JobStatusPublished {
		s.cache.BumpNamespace(ctx, jobListNamespace)
		s.cache.Delete(ctx, jobMetaCacheKey, "jobs:detail:"+existing.Slug)
		if s.enqueuer != nil {
			_ = s.enqueuer.EnqueueRevalidateISR([]string{"/", "/jobs/" + existing.Slug, "/remote/" + existing.Category})
		}
	}

	return UpdateJobResult{Job: updated, TriggeredReReview: reReview}, nil
}

func (s *EmployerService) SubmitJob(ctx context.Context, companyID, jobID int64) (sqlcgen.Job, error) {
	job, err := s.employer.SubmitJob(ctx, jobID, companyID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return sqlcgen.Job{}, domain.NewAppError(http.StatusBadRequest, "INVALID_JOB_STATE", "仅草稿或被驳回的岗位可提交审核")
		}
		return sqlcgen.Job{}, err
	}
	return job, nil
}

func (s *EmployerService) CloseJob(ctx context.Context, companyID, jobID int64) (sqlcgen.Job, error) {
	job, err := s.employer.CloseJob(ctx, jobID, companyID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return sqlcgen.Job{}, domain.NewAppError(http.StatusBadRequest, "JOB_ALREADY_CLOSED", "岗位不存在或已下架")
		}
		return sqlcgen.Job{}, err
	}
	s.cache.BumpNamespace(ctx, jobListNamespace)
	s.cache.Delete(ctx, jobMetaCacheKey, "jobs:detail:"+job.Slug)
	if s.enqueuer != nil {
		_ = s.enqueuer.EnqueueRevalidateISR([]string{"/", "/jobs/" + job.Slug, "/remote/" + job.Category})
	}
	return job, nil
}
