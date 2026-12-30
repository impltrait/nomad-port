package sqlcgen

import "time"

type User struct {
	ID                  int64      `json:"id"`
	Email               *string    `json:"email"`
	Phone               *string    `json:"phone"`
	DisplayName         string     `json:"display_name"`
	PasswordHash        string     `json:"-"`
	Role                string     `json:"role"`
	MembershipTier      string     `json:"membership_tier"`
	MembershipExpiresAt *time.Time `json:"membership_expires_at"`
	WechatOpenid        *string    `json:"wechat_openid"`
	WechatUnionid       *string    `json:"wechat_unionid"`
	Status              string     `json:"status"`
	Preferences         []byte     `json:"preferences"`
	CreatedAt           time.Time  `json:"created_at"`
	UpdatedAt           time.Time  `json:"updated_at"`
}

type Company struct {
	ID                     int64      `json:"id"`
	OwnerUserID            *int64     `json:"owner_user_id"`
	Slug                   string     `json:"slug"`
	Name                   string     `json:"name"`
	LegalName              string     `json:"legal_name"`
	Uscc                   *string    `json:"uscc"`
	BusinessLicenseUrl     string     `json:"business_license_url"`
	WebsiteUrl             string     `json:"website_url"`
	WechatMpUrl            string     `json:"wechat_mp_url"`
	CorporateEmail         string     `json:"corporate_email"`
	CorporateEmailVerified bool       `json:"corporate_email_verified"`
	ContactName            string     `json:"contact_name"`
	ContactTitle           string     `json:"contact_title"`
	IsOverseasEntity       bool       `json:"is_overseas_entity"`
	IsOutsourcingAgency    bool       `json:"is_outsourcing_agency"`
	VerifyStatus           string     `json:"verify_status"`
	RejectReason           string     `json:"reject_reason"`
	ReviewedBy             *int64     `json:"reviewed_by"`
	ReviewedAt             *time.Time `json:"reviewed_at"`
	TrustScore             int16      `json:"trust_score"`
	LogoUrl                string     `json:"logo_url"`
	Description            string     `json:"description"`
	CompanySize            string     `json:"company_size"`
	Industry               string     `json:"industry"`
	Headquarters           string     `json:"headquarters"`
	ProfileExtra           []byte     `json:"profile_extra"`
	CreatedAt              time.Time  `json:"created_at"`
	UpdatedAt              time.Time  `json:"updated_at"`
}

type CompanyMember struct {
	ID           int64     `json:"id"`
	CompanyID    int64     `json:"company_id"`
	UserID       int64     `json:"user_id"`
	MemberRole   string    `json:"member_role"`
	ContactTitle string    `json:"contact_title"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type Job struct {
	ID                 int64      `json:"id"`
	CompanyID          int64      `json:"company_id"`
	PostedByUserID     *int64     `json:"posted_by_user_id"`
	Slug               string     `json:"slug"`
	Title              string     `json:"title"`
	Category           string     `json:"category"`
	WorkMode           string     `json:"work_mode"`
	SourceType         string     `json:"source_type"`
	SalaryMin          int32      `json:"salary_min"`
	SalaryMax          int32      `json:"salary_max"`
	SalaryCurrency     string     `json:"salary_currency"`
	SalaryPeriod       string     `json:"salary_period"`
	SocialSecurityType string     `json:"social_security_type"`
	EnglishLevel       string     `json:"english_level"`
	IsOutsourcing      bool       `json:"is_outsourcing"`
	Tags               []string   `json:"tags"`
	LocationHint       string     `json:"location_hint"`
	ExperienceHint     string     `json:"experience_hint"`
	Summary            string     `json:"summary"`
	DescriptionMd      string     `json:"description_md"`
	ApplyType          string     `json:"apply_type"`
	ApplyTarget        string     `json:"apply_target"`
	Extra              []byte     `json:"extra"`
	Status             string     `json:"status"`
	RejectReason       string     `json:"reject_reason"`
	CloseReason        string     `json:"close_reason"`
	ReviewedBy         *int64     `json:"reviewed_by"`
	ReviewedAt         *time.Time `json:"reviewed_at"`
	SubmittedAt        *time.Time `json:"submitted_at"`
	IsFeatured         bool       `json:"is_featured"`
	FeaturedUntil      *time.Time `json:"featured_until"`
	RiskFlagCount      int32      `json:"risk_flag_count"`
	VerifiedRealCount  int32      `json:"verified_real_count"`
	ReviewNote         string     `json:"review_note"`
	PublishedAt        *time.Time `json:"published_at"`
	ExpiresAt          *time.Time `json:"expires_at"`
	ClosedAt           *time.Time `json:"closed_at"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
}

type JobFeedback struct {
	ID             int64      `json:"id"`
	JobID          int64      `json:"job_id"`
	CompanyID      int64      `json:"company_id"`
	ReporterUserID int64      `json:"reporter_user_id"`
	FeedbackType   string     `json:"feedback_type"`
	Comment        string     `json:"comment"`
	EvidenceUrls   []string   `json:"evidence_urls"`
	ReviewStatus   string     `json:"review_status"`
	ReviewedBy     *int64     `json:"reviewed_by"`
	ReviewedAt     *time.Time `json:"reviewed_at"`
	ReviewNote     string     `json:"review_note"`
	CreatedAt      time.Time  `json:"created_at"`
}

type AuditLog struct {
	ID           int64     `json:"id"`
	OperatorID   int64     `json:"operator_id"`
	OperatorName string    `json:"operator_name,omitempty"`
	TargetType   string    `json:"target_type"`
	TargetID     int64     `json:"target_id"`
	Action       string    `json:"action"`
	FromStatus   string    `json:"from_status"`
	ToStatus     string    `json:"to_status"`
	Reason       string    `json:"reason"`
	Metadata     []byte    `json:"metadata"`
	CreatedAt    time.Time `json:"created_at"`
}
