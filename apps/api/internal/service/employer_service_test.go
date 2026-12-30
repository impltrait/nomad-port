package service

import (
	"testing"

	"github.com/nomad-port/api/db/sqlcgen"
	"github.com/nomad-port/api/internal/domain"
)

func TestNeedsReModeration(t *testing.T) {
	published := sqlcgen.Job{
		Status:             domain.JobStatusPublished,
		Title:              "资深 Go 工程师",
		WorkMode:           "remote_cn",
		SalaryMin:          30000,
		SalaryMax:          45000,
		SalaryCurrency:     "CNY",
		SalaryPeriod:       "monthly",
		SocialSecurityType: "five_one",
		IsOutsourcing:      false,
		ApplyType:          "email",
		ApplyTarget:        "hr@example.com",
	}

	nonSensitive := EmployerJobInput{
		Title:              published.Title,
		WorkMode:           published.WorkMode,
		SalaryMin:          published.SalaryMin,
		SalaryMax:          published.SalaryMax,
		SalaryCurrency:     published.SalaryCurrency,
		SalaryPeriod:       published.SalaryPeriod,
		SocialSecurityType: published.SocialSecurityType,
		IsOutsourcing:      published.IsOutsourcing,
		ApplyType:          published.ApplyType,
		ApplyTarget:        published.ApplyTarget,
		Summary:            "更新了团队介绍",
	}
	if NeedsReModeration(published, nonSensitive) {
		t.Fatal("non-sensitive edit should NOT trigger re-moderation")
	}

	salaryChanged := nonSensitive
	salaryChanged.SalaryMin = 15000
	if !NeedsReModeration(published, salaryChanged) {
		t.Fatal("salary change on published job MUST trigger re-moderation")
	}

	applyChanged := nonSensitive
	applyChanged.ApplyTarget = "scam@evil.com"
	if !NeedsReModeration(published, applyChanged) {
		t.Fatal("apply target change on published job MUST trigger re-moderation")
	}

	draft := published
	draft.Status = domain.JobStatusDraft
	if NeedsReModeration(draft, salaryChanged) {
		t.Fatal("draft edit should not trigger re-moderation flag")
	}
}
