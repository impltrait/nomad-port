package service

import (
	"context"
	"net/http"
	"strings"

	"github.com/nomad-port/api/db/sqlcgen"
	"github.com/nomad-port/api/internal/domain"
	"github.com/nomad-port/api/internal/repository"
)

var validSubChannels = map[string]bool{
	"email":     true,
	"wechat_mp": true,
	"wecom":     true,
}

type SubscriptionService struct {
	subs *repository.SubscriptionRepository
}

func NewSubscriptionService(subs *repository.SubscriptionRepository) *SubscriptionService {
	return &SubscriptionService{subs: subs}
}

type UpsertSubscriptionInput struct {
	Channel    string   `json:"channel"`
	Target     string   `json:"target"`
	Categories []string `json:"categories"`
	WorkModes  []string `json:"work_modes"`
	Tags       []string `json:"tags"`
}

func (s *SubscriptionService) Upsert(ctx context.Context, userID int64, in UpsertSubscriptionInput) (sqlcgen.JobSubscription, error) {
	if !validSubChannels[in.Channel] {
		return sqlcgen.JobSubscription{}, domain.NewAppError(http.StatusBadRequest, "INVALID_CHANNEL", "推送渠道仅支持 email / wechat_mp / wecom")
	}
	target := strings.TrimSpace(in.Target)
	if in.Channel == "email" && !domain.IsValidEmail(target) {
		return sqlcgen.JobSubscription{}, domain.NewAppError(http.StatusBadRequest, "INVALID_EMAIL", "订阅邮箱格式不正确")
	}
	if in.Channel == "wecom" && !domain.IsValidHTTPURL(target) {
		return sqlcgen.JobSubscription{}, domain.NewAppError(http.StatusBadRequest, "INVALID_WEBHOOK", "企业微信 Webhook 需为有效 http/https 地址")
	}
	if target == "" {
		return sqlcgen.JobSubscription{}, domain.NewAppError(http.StatusBadRequest, "INVALID_TARGET", "请填写接收地址或微信 OpenID")
	}

	cats := make([]string, 0, len(in.Categories))
	for _, c := range in.Categories {
		if domain.ValidCategories[c] {
			cats = append(cats, c)
		}
	}
	modes := make([]string, 0, len(in.WorkModes))
	for _, m := range in.WorkModes {
		if domain.ValidWorkModes[m] {
			modes = append(modes, m)
		}
	}
	tags := domain.NormalizeTags(in.Tags, 10)

	return s.subs.Upsert(ctx, sqlcgen.UpsertSubscriptionParams{
		UserID:     &userID,
		Channel:    in.Channel,
		Target:     target,
		Categories: cats,
		WorkModes:  modes,
		Tags:       tags,
	})
}

func (s *SubscriptionService) ListByUser(ctx context.Context, userID int64) ([]sqlcgen.JobSubscription, error) {
	return s.subs.ListByUser(ctx, userID)
}

func (s *SubscriptionService) Toggle(ctx context.Context, id, userID int64, isActive bool) (sqlcgen.JobSubscription, error) {
	return s.subs.Toggle(ctx, id, userID, isActive)
}

func (s *SubscriptionService) Delete(ctx context.Context, id, userID int64) error {
	return s.subs.Delete(ctx, id, userID)
}
