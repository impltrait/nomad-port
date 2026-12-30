package service

import (
	"testing"

	"github.com/nomad-port/api/db/sqlcgen"
)

func TestExtractSkillsFromText(t *testing.T) {
	got := ExtractSkillsFromText("5年 Golang 与 Postgres 高并发后端经验，熟悉 Redis、NextJS、RAG。", []string{"Kubernetes"})
	wantSet := map[string]bool{"kubernetes": true, "go": true, "postgresql": true, "redis": true, "nextjs": true, "rag": true}
	for k := range wantSet {
		found := false
		for _, g := range got {
			if g == k {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("expected skill %q in %v", k, got)
		}
	}
}

func TestScoreJobMatch(t *testing.T) {
	profile := sqlcgen.ResumeProfile{
		Skills:              []string{"go", "postgresql", "redis"},
		PreferredCategories: []string{"backend"},
		PreferredWorkModes:  []string{"remote_cn"},
		EnglishLevel:        "reading",
	}
	job := sqlcgen.JobListItemRow{
		Title:               "Senior Go Engineer",
		Category:            "backend",
		WorkMode:            "remote_cn",
		EnglishLevel:        "reading",
		Tags:                []string{"go", "postgresql", "redis", "kafka"},
		CompanyVerifyStatus: "approved",
		CompanyTrustScore:   95,
		IsOutsourcing:       false,
	}
	res := ScoreJobMatch(profile, job)
	if res.Score < 80 {
		t.Fatalf("expected high match score >= 80, got %d", res.Score)
	}
	if len(res.MatchedSkills) != 3 || len(res.MissingSkills) != 1 {
		t.Fatalf("unexpected skill diff: matched=%v missing=%v", res.MatchedSkills, res.MissingSkills)
	}
}
