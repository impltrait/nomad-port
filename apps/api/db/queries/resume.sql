-- name: UpsertResumeProfile :one
INSERT INTO resume_profiles (
    user_id, headline, raw_text, skills, preferred_categories, preferred_work_modes,
    english_level, target_salary_min
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8
)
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
          english_level, target_salary_min, updated_at;

-- name: GetResumeProfileByUser :one
SELECT user_id, headline, raw_text, skills, preferred_categories, preferred_work_modes,
       english_level, target_salary_min, updated_at
FROM resume_profiles
WHERE user_id = $1
LIMIT 1;
