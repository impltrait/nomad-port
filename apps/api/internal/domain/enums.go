package domain

// 统一账号角色（普通用户默认 seeker，通过绑定 approved 企业解锁招聘能力）
const (
	RoleSeeker   = "seeker"
	RoleReviewer = "reviewer"
	RoleAdmin    = "admin"

	TierFree = "free"
	TierPro  = "pro"
)

// 企业 KYB 认证状态机
const (
	CompanyStatusPending   = "pending"
	CompanyStatusApproved  = "approved"
	CompanyStatusRejected  = "rejected"
	CompanyStatusSuspended = "suspended"
)

// 岗位 Pre-Moderation 状态机
const (
	JobStatusDraft         = "draft"
	JobStatusPendingReview = "pending_review"
	JobStatusPublished     = "published"
	JobStatusRejected      = "rejected"
	JobStatusClosed        = "closed"
)

// 岗位工作模式（中国市场深度适配）
var ValidWorkModes = map[string]bool{
	"remote_cn":        true,
	"hybrid_cn":        true,
	"overseas_async":   true,
	"contract_project": true,
}

// 岗位分类
var ValidCategories = map[string]bool{
	"backend":   true,
	"frontend":  true,
	"fullstack": true,
	"ai":        true,
	"mobile":    true,
	"devops":    true,
	"product":   true,
	"design":    true,
	"data":      true,
	"marketing": true,
	"ops":       true,
	"other":     true,
}

// 社保/合规类型
var ValidSocialSecurityTypes = map[string]bool{
	"five_one":     true,
	"eor":          true,
	"self_managed": true,
	"none":         true,
}

// 英语等级
var ValidEnglishLevels = map[string]bool{
	"none":    true,
	"reading": true,
	"working": true,
	"fluent":  true,
}

// 币种与计薪周期
var ValidCurrencies = map[string]bool{
	"CNY": true,
	"USD": true,
	"HKD": true,
	"SGD": true,
	"EUR": true,
	"GBP": true,
}

var ValidSalaryPeriods = map[string]bool{
	"monthly": true,
	"yearly":  true,
	"hourly":  true,
	"project": true,
}

// 投递方式
var ValidApplyTypes = map[string]bool{
	"external_url": true,
	"email":        true,
	"wechat":       true,
}

// 岗位来源
var ValidSourceTypes = map[string]bool{
	"curated_direct": true,
	"aggregated":     true,
}

// 岗位审核状态
var ValidJobReviewStatuses = map[string]bool{
	"published": true,
	"rejected":  true,
	"closed":    true,
}

// 企业审核状态
var ValidCompanyVerifyStatuses = map[string]bool{
	"pending":   true,
	"approved":  true,
	"rejected":  true,
	"suspended": true,
}

// 众包反馈类型
var ValidFeedbackTypes = map[string]bool{
	"fake_remote":        true,
	"hidden_outsourcing": true,
	"salary_mismatch":    true,
	"ghost_job":          true,
	"verified_real":      true,
}

var ValidFeedbackReviewStatuses = map[string]bool{
	"confirmed": true,
	"dismissed": true,
}
