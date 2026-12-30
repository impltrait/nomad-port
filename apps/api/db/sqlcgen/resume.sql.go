package sqlcgen

import (
	"context"
	"time"
)

type ResumeProfile struct {
	UserID              int64     `json:"user_id"`
	Headline            string    `json:"headline"`
	RawText             string    `json:"raw_text"`
	Skills              []string  `json:"skills"`
	PreferredCategories []string  `json:"preferred_categories"`
	PreferredWorkModes  []string  `json:"preferred_work_modes"`
	EnglishLevel        string    `json:"english_level"`
	TargetSalaryMin     int32     `json:"target_salary_min"`
	UpdatedAt           time.Time `json:"updated_at"`
}

func (q *Queries) UpsertResumeProfile(ctx context.Context, p ResumeProfile) (ResumeProfile, error) {
	row := q.db.QueryRow(ctx, `
		INSERT INTO resume_profiles (
		    user_id, headline, raw_text, skills, preferred_categories, preferred_work_modes,
		    english_level, target_salary_min
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (user_id)
		DO UPDATE SET
		    headline = EXCLUDED.headline,
		    raw_text = EXCLUDED.raw_text,
		    skills = EXCLUDED.skills,
		    preferred_categories = EXCLUDED.preferred_categories,
		    preferred_work_modes = EXCLUDED.preferred_work_modes,
		    english_level = EXCLUDED.english_level,
		    target_salary_min = EXCLUDED.target_salary_min,
		    updated_at = NOW()
		RETURNING user_id, headline, raw_text, skills, preferred_categories, preferred_work_modes,
		          english_level, target_salary_min, updated_at`,
		p.UserID, p.Headline, p.RawText,
		nonNilSlice(p.Skills), nonNilSlice(p.PreferredCategories), nonNilSlice(p.PreferredWorkModes),
		p.EnglishLevel, p.TargetSalaryMin,
	)
	var out ResumeProfile
	err := row.Scan(
		&out.UserID, &out.Headline, &out.RawText, &out.Skills,
		&out.PreferredCategories, &out.PreferredWorkModes,
		&out.EnglishLevel, &out.TargetSalaryMin, &out.UpdatedAt,
	)
	out.Skills = nonNilSlice(out.Skills)
	out.PreferredCategories = nonNilSlice(out.PreferredCategories)
	out.PreferredWorkModes = nonNilSlice(out.PreferredWorkModes)
	return out, err
}

func (q *Queries) GetResumeProfileByUser(ctx context.Context, userID int64) (ResumeProfile, error) {
	row := q.db.QueryRow(ctx, `
		SELECT user_id, headline, raw_text, skills, preferred_categories, preferred_work_modes,
		       english_level, target_salary_min, updated_at
		FROM resume_profiles
		WHERE user_id = $1 LIMIT 1`, userID)
	var out ResumeProfile
	err := row.Scan(
		&out.UserID, &out.Headline, &out.RawText, &out.Skills,
		&out.PreferredCategories, &out.PreferredWorkModes,
		&out.EnglishLevel, &out.TargetSalaryMin, &out.UpdatedAt,
	)
	out.Skills = nonNilSlice(out.Skills)
	out.PreferredCategories = nonNilSlice(out.PreferredCategories)
	out.PreferredWorkModes = nonNilSlice(out.PreferredWorkModes)
	return out, err
}
