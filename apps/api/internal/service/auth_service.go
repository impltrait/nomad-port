package service

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/nomad-port/api/db/sqlcgen"
	"github.com/nomad-port/api/internal/domain"
	"github.com/nomad-port/api/internal/platform/auth"
	"github.com/nomad-port/api/internal/platform/captcha"
	"github.com/nomad-port/api/internal/repository"
)

type AuthService struct {
	users    *repository.UserRepository
	employer *repository.EmployerRepository
	tokens   *auth.TokenManager
	captcha  *captcha.Manager
}

func NewAuthService(
	users *repository.UserRepository,
	employer *repository.EmployerRepository,
	tokens *auth.TokenManager,
	capMgr *captcha.Manager,
) *AuthService {
	return &AuthService{
		users:    users,
		employer: employer,
		tokens:   tokens,
		captcha:  capMgr,
	}
}

type RegisterInput struct {
	Email       string `json:"email"`
	Password    string `json:"password"`
	DisplayName string `json:"display_name"`
	CaptchaID   string `json:"captcha_id"`
	CaptchaCode string `json:"captcha_code"`
}

type LoginInput struct {
	Email       string `json:"email"`
	Password    string `json:"password"`
	CaptchaID   string `json:"captcha_id"`
	CaptchaCode string `json:"captcha_code"`
}

type CompanyBrief struct {
	ID           int64  `json:"id"`
	Name         string `json:"name"`
	VerifyStatus string `json:"verify_status"`
}

type UserProfileResponse struct {
	sqlcgen.User
	Company *CompanyBrief `json:"company,omitempty"`
}

type AuthResponse struct {
	Token string              `json:"token"`
	User  UserProfileResponse `json:"user"`
}

func (s *AuthService) GenerateCaptcha(ctx context.Context) (captcha.Challenge, error) {
	return s.captcha.Generate(ctx)
}

func (s *AuthService) Register(ctx context.Context, in RegisterInput) (*AuthResponse, error) {
	if !s.captcha.Verify(ctx, in.CaptchaID, in.CaptchaCode) {
		return nil, domain.NewAppError(http.StatusBadRequest, "INVALID_CAPTCHA", "图形验证码错误或已过期，请刷新后重试")
	}

	email := strings.ToLower(strings.TrimSpace(in.Email))
	if !domain.IsValidEmail(email) {
		return nil, domain.NewAppError(http.StatusBadRequest, "INVALID_EMAIL", "邮箱格式不正确")
	}
	if len(in.Password) < 8 {
		return nil, domain.NewAppError(http.StatusBadRequest, "WEAK_PASSWORD", "密码长度不能少于 8 位")
	}
	displayName := strings.TrimSpace(in.DisplayName)
	if displayName == "" {
		displayName = strings.Split(email, "@")[0]
	}

	hash, err := auth.HashPassword(in.Password)
	if err != nil {
		return nil, domain.ErrInternal
	}

	user, err := s.users.Create(ctx, sqlcgen.CreateUserParams{
		Email:          &email,
		DisplayName:    displayName,
		PasswordHash:   hash,
		Role:           domain.RoleSeeker,
		MembershipTier: domain.TierFree,
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, domain.NewAppError(http.StatusConflict, "EMAIL_EXISTS", "该邮箱已注册")
		}
		return nil, err
	}

	token, err := s.tokens.Issue(user.ID, user.Role, user.MembershipTier)
	if err != nil {
		return nil, domain.ErrInternal
	}
	return &AuthResponse{
		Token: token,
		User:  UserProfileResponse{User: user},
	}, nil
}

func (s *AuthService) Login(ctx context.Context, in LoginInput) (*AuthResponse, error) {
	if !s.captcha.Verify(ctx, in.CaptchaID, in.CaptchaCode) {
		return nil, domain.NewAppError(http.StatusBadRequest, "INVALID_CAPTCHA", "图形验证码错误或已过期，请刷新后重试")
	}

	email := strings.ToLower(strings.TrimSpace(in.Email))
	if !domain.IsValidEmail(email) || in.Password == "" {
		return nil, domain.NewAppError(http.StatusBadRequest, "INVALID_CREDENTIALS", "请输入正确的邮箱和密码")
	}
	user, err := s.users.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.NewAppError(http.StatusUnauthorized, "INVALID_CREDENTIALS", "邮箱或密码错误")
		}
		return nil, err
	}
	if user.Status != "active" {
		return nil, domain.NewAppError(http.StatusForbidden, "ACCOUNT_SUSPENDED", "账号已被限制登录")
	}
	if !auth.CheckPassword(user.PasswordHash, in.Password) {
		return nil, domain.NewAppError(http.StatusUnauthorized, "INVALID_CREDENTIALS", "邮箱或密码错误")
	}
	token, err := s.tokens.Issue(user.ID, user.Role, user.MembershipTier)
	if err != nil {
		return nil, domain.ErrInternal
	}
	profile := s.attachCompany(ctx, user)
	return &AuthResponse{Token: token, User: profile}, nil
}

func (s *AuthService) GetProfile(ctx context.Context, userID int64) (UserProfileResponse, error) {
	user, err := s.users.GetByID(ctx, userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return UserProfileResponse{}, domain.ErrNotFound
		}
		return UserProfileResponse{}, err
	}
	return s.attachCompany(ctx, user), nil
}

func (s *AuthService) attachCompany(ctx context.Context, user sqlcgen.User) UserProfileResponse {
	res := UserProfileResponse{User: user}
	if s.employer != nil {
		if c, err := s.employer.GetActiveCompanyByUserID(ctx, user.ID); err == nil {
			res.Company = &CompanyBrief{
				ID:           c.ID,
				Name:         c.Name,
				VerifyStatus: c.VerifyStatus,
			}
		}
	}
	return res
}
