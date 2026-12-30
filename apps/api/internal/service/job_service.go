package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/nomad-port/api/db/sqlcgen"
	"github.com/nomad-port/api/internal/domain"
	"github.com/nomad-port/api/internal/platform/cache"
	"github.com/nomad-port/api/internal/platform/queue"
	"github.com/nomad-port/api/internal/repository"
)

const (
	jobListNamespace = "jobs:list"
	jobMetaCacheKey  = "jobs:meta:v1"
)

type JobService struct {
	jobs      *repository.JobRepository
	companies *repository.CompanyRepository
	feedbacks *repository.FeedbackRepository
	cache     *cache.MultiLevel
	enqueuer  *queue.Enqueuer
}

func NewJobService(
	jobs *repository.JobRepository,
	companies *repository.CompanyRepository,
	feedbacks *repository.FeedbackRepository,
	cache *cache.MultiLevel,
	enqueuer *queue.Enqueuer,
) *JobService {
	return &JobService{
		jobs:      jobs,
		companies: companies,
		feedbacks: feedbacks,
		cache:     cache,
		enqueuer:  enqueuer,
	}
}

type JobFilter struct {
	Q                  string
	Category           string
	WorkMode           string
	SourceType         string
	SocialSecurityType string
	EnglishLevel       string
	IsOutsourcing      *bool
	FeaturedOnly       *bool
	Tags               []string
	Page               int
	PageSize           int
}

type JobListResult struct {
	Items    []sqlcgen.JobListItemRow `json:"items"`
	Total    int64                    `json:"total"`
	Page     int                      `json:"page"`
	PageSize int                      `json:"page_size"`
}

func (s *JobService) ListPublished(ctx context.Context, f JobFilter) (JobListResult, error) {
	if f.Page < 1 {
		f.Page = 1
	}
	if f.PageSize < 1 || f.PageSize > 50 {
		f.PageSize = 20
	}
	f.Tags = domain.NormalizeTags(f.Tags, 6)
	sort.Strings(f.Tags)

	ver := s.cache.GetNamespaceVersion(ctx, jobListNamespace)
	rawKey, _ := json.Marshal(f)
	sum := sha256.Sum256(rawKey)
	cacheKey := fmt.Sprintf("jobs:list:v%d:%s", ver, hex.EncodeToString(sum[:8]))

	return cache.GetOrLoad(ctx, s.cache, cacheKey, 20*time.Second, 2*time.Minute, func(ctx context.Context) (JobListResult, error) {
		params := sqlcgen.ListPublishedJobsParams{
			Limit:              int32(f.PageSize),
			Offset:             int32((f.Page - 1) * f.PageSize),
			Q:                  nilIfEmpty(strings.TrimSpace(f.Q)),
			Category:           nilIfEmpty(f.Category),
			WorkMode:           nilIfEmpty(f.WorkMode),
			SourceType:         nilIfEmpty(f.SourceType),
			SocialSecurityType: nilIfEmpty(f.SocialSecurityType),
			EnglishLevel:       nilIfEmpty(f.EnglishLevel),
			IsOutsourcing:      f.IsOutsourcing,
			FeaturedOnly:       f.FeaturedOnly,
			Tags:               f.Tags,
		}
		items, err := s.jobs.ListPublished(ctx, params)
		if err != nil {
			return JobListResult{}, err
		}
		total, err := s.jobs.CountPublished(ctx, params)
		if err != nil {
			return JobListResult{}, err
		}
		return JobListResult{
			Items:    items,
			Total:    total,
			Page:     f.Page,
			PageSize: f.PageSize,
		}, nil
	})
}

type JobMeta struct {
	Categories []sqlcgen.FacetCount `json:"categories"`
	WorkModes  []sqlcgen.FacetCount `json:"work_modes"`
	TopTags    []sqlcgen.FacetCount `json:"top_tags"`
}

func (s *JobService) GetMeta(ctx context.Context) (JobMeta, error) {
	return cache.GetOrLoad(ctx, s.cache, jobMetaCacheKey, 60*time.Second, 5*time.Minute, func(ctx context.Context) (JobMeta, error) {
		cats, err := s.jobs.GetCategoryCounts(ctx)
		if err != nil {
			return JobMeta{}, err
		}
		modes, err := s.jobs.GetWorkModeCounts(ctx)
		if err != nil {
			return JobMeta{}, err
		}
		tags, err := s.jobs.GetTopTags(ctx, 20)
		if err != nil {
			return JobMeta{}, err
		}
		return JobMeta{
			Categories: cats,
			WorkModes:  modes,
			TopTags:    tags,
		}, nil
	})
}

type JobDetailResponse struct {
	Job             sqlcgen.JobDetailRow           `json:"job"`
	FeedbackSummary []sqlcgen.FacetCount           `json:"feedback_summary"`
	Feedbacks       []sqlcgen.ConfirmedFeedbackRow `json:"feedbacks"`
}

func (s *JobService) GetPublishedBySlug(ctx context.Context, slug string) (JobDetailResponse, error) {
	cacheKey := "jobs:detail:" + slug
	return cache.GetOrLoad(ctx, s.cache, cacheKey, 30*time.Second, 3*time.Minute, func(ctx context.Context) (JobDetailResponse, error) {
		job, err := s.jobs.GetPublishedBySlug(ctx, slug)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return JobDetailResponse{}, domain.ErrNotFound
			}
			return JobDetailResponse{}, err
		}
		summary, err := s.feedbacks.GetSummaryByJob(ctx, job.ID)
		if err != nil {
			summary = []sqlcgen.FacetCount{}
		}
		list, err := s.feedbacks.ListConfirmedByJob(ctx, job.ID, 20)
		if err != nil {
			list = []sqlcgen.ConfirmedFeedbackRow{}
		}
		return JobDetailResponse{
			Job:             job,
			FeedbackSummary: summary,
			Feedbacks:       list,
		}, nil
	})
}

type CreateJobInput struct {
	CompanyID          int64          `json:"company_id"`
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
}

func (s *JobService) Create(ctx context.Context, userID int64, role string, in CreateJobInput) (sqlcgen.Job, error) {
	if err := validateCreateJobInput(in); err != nil {
		return sqlcgen.Job{}, err
	}
	company, err := s.companies.GetByID(ctx, in.CompanyID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return sqlcgen.Job{}, domain.NewAppError(http.StatusBadRequest, "COMPANY_NOT_FOUND", "关联企业不存在")
		}
		return sqlcgen.Job{}, err
	}
	if company.VerifyStatus == domain.CompanyStatusSuspended {
		return sqlcgen.Job{}, domain.NewAppError(http.StatusForbidden, "COMPANY_SUSPENDED", "该企业已被封禁，禁止发布新岗位")
	}

	tags := domain.NormalizeTags(in.Tags, 8)
	extraBytes := []byte("{}")
	if len(in.Extra) > 0 {
		if b, err := json.Marshal(in.Extra); err == nil {
			extraBytes = b
		}
	}

	status := "pending_review"
	var publishedAt, expiresAt *time.Time
	if role == domain.RoleAdmin && company.VerifyStatus == domain.CompanyStatusApproved {
		status = "published"
		now := time.Now()
		exp := now.Add(45 * 24 * time.Hour)
		publishedAt = &now
		expiresAt = &exp
	}

	locHint := strings.TrimSpace(in.LocationHint)
	if locHint == "" {
		locHint = "中国大陆全境可远程"
	}

	job, err := s.jobs.Create(ctx, sqlcgen.CreateJobParams{
		CompanyID:          in.CompanyID,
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
		Tags:               tags,
		LocationHint:       locHint,
		ExperienceHint:     strings.TrimSpace(in.ExperienceHint),
		Summary:            strings.TrimSpace(in.Summary),
		DescriptionMd:      strings.TrimSpace(in.DescriptionMd),
		ApplyType:          in.ApplyType,
		ApplyTarget:        strings.TrimSpace(in.ApplyTarget),
		Extra:              extraBytes,
		Status:             status,
		IsFeatured:         false,
		PublishedAt:        publishedAt,
		ExpiresAt:          expiresAt,
	})
	if err != nil {
		return sqlcgen.Job{}, err
	}

	if status == "published" {
		s.invalidateJobCaches(ctx, job.Slug, job.Category)
		if s.enqueuer != nil {
			_ = s.enqueuer.EnqueueRevalidateISR([]string{"/", "/jobs/" + job.Slug, "/remote/" + job.Category})
			_ = s.enqueuer.EnqueueComputeEmbedding(job.ID)
			_ = s.enqueuer.EnqueueNotifySubscribers(queue.NotifySubscribersPayload{
				JobID:    job.ID,
				Slug:     job.Slug,
				Title:    job.Title,
				Category: job.Category,
				WorkMode: job.WorkMode,
			})
		}
	}

	return job, nil
}

func (s *JobService) invalidateJobCaches(ctx context.Context, slug, category string) {
	s.cache.BumpNamespace(ctx, jobListNamespace)
	s.cache.Delete(ctx, jobMetaCacheKey, "jobs:detail:"+slug)
}

func validateCreateJobInput(in CreateJobInput) error {
	if in.CompanyID <= 0 {
		return domain.NewAppError(http.StatusBadRequest, "INVALID_COMPANY", "请选择所属企业")
	}
	if len(strings.TrimSpace(in.Title)) < 4 {
		return domain.NewAppError(http.StatusBadRequest, "INVALID_TITLE", "岗位标题至少 4 个字符")
	}
	if !domain.ValidCategories[in.Category] {
		return domain.NewAppError(http.StatusBadRequest, "INVALID_CATEGORY", "不支持的岗位分类")
	}
	if !domain.ValidWorkModes[in.WorkMode] {
		return domain.NewAppError(http.StatusBadRequest, "INVALID_WORK_MODE", "不支持的工作模式")
	}
	if in.SalaryMin <= 0 || in.SalaryMax < in.SalaryMin {
		return domain.NewAppError(http.StatusBadRequest, "INVALID_SALARY", "请填写透明有效的薪资区间（最低薪资 > 0 且最高 >= 最低）")
	}
	if !domain.ValidCurrencies[in.SalaryCurrency] {
		return domain.NewAppError(http.StatusBadRequest, "INVALID_CURRENCY", "不支持的币种")
	}
	if !domain.ValidSalaryPeriods[in.SalaryPeriod] {
		return domain.NewAppError(http.StatusBadRequest, "INVALID_PERIOD", "不支持的计薪周期")
	}
	if !domain.ValidSocialSecurityTypes[in.SocialSecurityType] {
		return domain.NewAppError(http.StatusBadRequest, "INVALID_SOCIAL_SECURITY", "请明确五险一金/EOR合规情况")
	}
	if !domain.ValidEnglishLevels[in.EnglishLevel] {
		return domain.NewAppError(http.StatusBadRequest, "INVALID_ENGLISH_LEVEL", "不支持的英语等级要求")
	}
	if len(strings.TrimSpace(in.DescriptionMd)) < 20 {
		return domain.NewAppError(http.StatusBadRequest, "INVALID_DESCRIPTION", "岗位详情至少 20 个字符")
	}
	if !domain.ValidApplyTypes[in.ApplyType] || strings.TrimSpace(in.ApplyTarget) == "" {
		return domain.NewAppError(http.StatusBadRequest, "INVALID_APPLY", "请填写有效的直投方式与投递地址")
	}
	if in.ApplyType == "email" && !domain.IsValidEmail(in.ApplyTarget) {
		return domain.NewAppError(http.StatusBadRequest, "INVALID_APPLY_EMAIL", "投递邮箱格式不正确")
	}
	if in.ApplyType == "external_url" && !domain.IsValidHTTPURL(in.ApplyTarget) {
		return domain.NewAppError(http.StatusBadRequest, "INVALID_APPLY_URL", "投递链接需以 http:// 或 https:// 开头")
	}
	return nil
}

func nilIfEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
