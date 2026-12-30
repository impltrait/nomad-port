package service

import (
	"context"
	"errors"
	"math"
	"net/http"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/nomad-port/api/db/sqlcgen"
	"github.com/nomad-port/api/internal/domain"
	"github.com/nomad-port/api/internal/repository"
)

type MatchService struct {
	resumes *repository.ResumeRepository
	jobs    *repository.JobRepository
}

func NewMatchService(resumes *repository.ResumeRepository, jobs *repository.JobRepository) *MatchService {
	return &MatchService{resumes: resumes, jobs: jobs}
}

type UpsertResumeInput struct {
	Headline            string   `json:"headline"`
	RawText             string   `json:"raw_text"`
	Skills              []string `json:"skills"`
	PreferredCategories []string `json:"preferred_categories"`
	PreferredWorkModes  []string `json:"preferred_work_modes"`
	EnglishLevel        string   `json:"english_level"`
	TargetSalaryMin     int32    `json:"target_salary_min"`
}

var knownSkillDictionary = []string{
	"go", "golang", "postgresql", "postgres", "redis", "nextjs", "react", "typescript",
	"tailwind", "python", "llm", "rag", "pgvector", "kubernetes", "docker", "terraform",
	"kafka", "clickhouse", "sql", "airflow", "figma", "seo", "growth", "saas",
	"distributed-systems", "fintech", "observability", "linux", "product",
}

func ExtractSkillsFromText(raw string, explicit []string) []string {
	merged := make([]string, 0, len(explicit)+8)
	merged = append(merged, explicit...)
	lower := strings.ToLower(raw)
	for _, kw := range knownSkillDictionary {
		if strings.Contains(lower, kw) {
			if kw == "golang" {
				merged = append(merged, "go")
			} else if kw == "postgres" {
				merged = append(merged, "postgresql")
			} else {
				merged = append(merged, kw)
			}
		}
	}
	return domain.NormalizeTags(merged, 20)
}

func (s *MatchService) SaveProfile(ctx context.Context, userID int64, in UpsertResumeInput) (sqlcgen.ResumeProfile, error) {
	eng := in.EnglishLevel
	if eng == "" {
		eng = "reading"
	}
	if !domain.ValidEnglishLevels[eng] {
		return sqlcgen.ResumeProfile{}, domain.NewAppError(http.StatusBadRequest, "INVALID_ENGLISH_LEVEL", "不支持的英语等级")
	}
	skills := ExtractSkillsFromText(in.RawText, in.Skills)
	if len(skills) == 0 {
		return sqlcgen.ResumeProfile{}, domain.NewAppError(http.StatusBadRequest, "SKILLS_REQUIRED", "请填写至少一项技能关键词或在简历文本中包含技术栈")
	}
	if in.TargetSalaryMin < 0 {
		return sqlcgen.ResumeProfile{}, domain.NewAppError(http.StatusBadRequest, "INVALID_SALARY", "期望薪资不能为负数")
	}

	return s.resumes.Upsert(ctx, sqlcgen.ResumeProfile{
		UserID:              userID,
		Headline:            strings.TrimSpace(in.Headline),
		RawText:             strings.TrimSpace(in.RawText),
		Skills:              skills,
		PreferredCategories: domain.NormalizeTags(in.PreferredCategories, 6),
		PreferredWorkModes:  domain.NormalizeTags(in.PreferredWorkModes, 4),
		EnglishLevel:        eng,
		TargetSalaryMin:     in.TargetSalaryMin,
	})
}

func (s *MatchService) GetProfile(ctx context.Context, userID int64) (*sqlcgen.ResumeProfile, error) {
	p, err := s.resumes.GetByUser(ctx, userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &p, nil
}

type MatchResultItem struct {
	Job           sqlcgen.JobListItemRow `json:"job"`
	Score         int                    `json:"score"`
	MatchedSkills []string               `json:"matched_skills"`
	MissingSkills []string               `json:"missing_skills"`
	Reasons       []string               `json:"reasons"`
}

func (s *MatchService) MatchJobsForUser(ctx context.Context, userID int64, limit int) ([]MatchResultItem, error) {
	profile, err := s.resumes.GetByUser(ctx, userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.NewAppError(http.StatusBadRequest, "PROFILE_REQUIRED", "请先保存你的简历技能画像")
		}
		return nil, err
	}
	return s.matchAgainstProfile(ctx, profile, limit)
}

func (s *MatchService) PreviewMatch(ctx context.Context, in UpsertResumeInput, limit int) ([]MatchResultItem, error) {
	eng := in.EnglishLevel
	if !domain.ValidEnglishLevels[eng] {
		eng = "reading"
	}
	profile := sqlcgen.ResumeProfile{
		Skills:              ExtractSkillsFromText(in.RawText, in.Skills),
		PreferredCategories: domain.NormalizeTags(in.PreferredCategories, 6),
		PreferredWorkModes:  domain.NormalizeTags(in.PreferredWorkModes, 4),
		EnglishLevel:        eng,
		TargetSalaryMin:     in.TargetSalaryMin,
	}
	if len(profile.Skills) == 0 {
		return nil, domain.NewAppError(http.StatusBadRequest, "SKILLS_REQUIRED", "请至少输入一个技能关键词或粘贴简历内容")
	}
	return s.matchAgainstProfile(ctx, profile, limit)
}

func (s *MatchService) matchAgainstProfile(ctx context.Context, profile sqlcgen.ResumeProfile, limit int) ([]MatchResultItem, error) {
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	jobs, err := s.jobs.ListPublished(ctx, sqlcgen.ListPublishedJobsParams{
		Limit:  100,
		Offset: 0,
	})
	if err != nil {
		return nil, err
	}
	results := make([]MatchResultItem, 0, len(jobs))
	for _, j := range jobs {
		results = append(results, ScoreJobMatch(profile, j))
	}
	sort.Slice(results, func(i, j int) bool {
		if results[i].Score != results[j].Score {
			return results[i].Score > results[j].Score
		}
		return results[i].Job.CompanyTrustScore > results[j].Job.CompanyTrustScore
	})
	if len(results) > limit {
		results = results[:limit]
	}
	return results, nil
}

var englishRank = map[string]int{
	"none":    0,
	"reading": 1,
	"working": 2,
	"fluent":  3,
}

func ScoreJobMatch(profile sqlcgen.ResumeProfile, job sqlcgen.JobListItemRow) MatchResultItem {
	userSkills := make(map[string]bool, len(profile.Skills))
	for _, s := range profile.Skills {
		userSkills[strings.ToLower(s)] = true
	}

	matched := []string{}
	missing := []string{}
	for _, tag := range job.Tags {
		key := strings.ToLower(tag)
		if userSkills[key] {
			matched = append(matched, tag)
		} else {
			missing = append(missing, tag)
		}
	}

	skillScore := 0.0
	if len(job.Tags) > 0 {
		skillScore = (float64(len(matched)) / float64(len(job.Tags))) * 55.0
	} else {
		skillScore = 25.0
	}

	reasons := []string{}
	if len(matched) > 0 {
		reasons = append(reasons, "命中核心技能: "+strings.Join(matched, ", "))
	}

	prefScore := 0.0
	catMatched := len(profile.PreferredCategories) == 0 || contains(profile.PreferredCategories, job.Category)
	modeMatched := len(profile.PreferredWorkModes) == 0 || contains(profile.PreferredWorkModes, job.WorkMode)
	if catMatched {
		prefScore += 10
		if len(profile.PreferredCategories) > 0 {
			reasons = append(reasons, "符合目标岗位方向")
		}
	}
	if modeMatched {
		prefScore += 10
		if len(profile.PreferredWorkModes) > 0 {
			reasons = append(reasons, "符合偏好远程模式")
		}
	}

	userEng := englishRank[profile.EnglishLevel]
	jobEng := englishRank[job.EnglishLevel]
	engScore := 15.0
	if userEng < jobEng {
		diff := jobEng - userEng
		engScore = math.Max(0, 15.0-float64(diff)*7.5)
	} else if jobEng > 0 {
		reasons = append(reasons, "英语水平完全满足")
	}

	trustScore := (float64(job.CompanyTrustScore) / 100.0) * 10.0
	if !job.IsOutsourcing && (job.CompanyVerifyStatus == "approved" || job.CompanyVerifyStatus == "verified") {
		reasons = append(reasons, "工商核验直招零外包")
	}

	total := int(math.Round(skillScore + prefScore + engScore + trustScore))
	if total > 100 {
		total = 100
	}
	if total < 0 {
		total = 0
	}

	return MatchResultItem{
		Job:           job,
		Score:         total,
		MatchedSkills: matched,
		MissingSkills: missing,
		Reasons:       reasons,
	}
}

func contains(list []string, target string) bool {
	for _, s := range list {
		if strings.EqualFold(s, target) {
			return true
		}
	}
	return false
}
