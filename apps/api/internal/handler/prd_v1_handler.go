package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/nomad-port/api/internal/domain"
	"github.com/nomad-port/api/internal/middleware"
	"github.com/nomad-port/api/internal/repository"
)

type PRDv1Handler struct {
	repo *repository.EmployerRepository
}

func NewPRDv1Handler(repo *repository.EmployerRepository) *PRDv1Handler {
	return &PRDv1Handler{repo: repo}
}

func (h *PRDv1Handler) ListFavorites(c *gin.Context) {
	uid, okU := middleware.GetUserID(c)
	if !okU {
		handleErr(c, domain.ErrUnauthorized)
		return
	}
	ids, err := h.repo.ListFavoriteJobIDs(c.Request.Context(), uid)
	if err != nil {
		handleErr(c, err)
		return
	}
	ok(c, ids)
}

func (h *PRDv1Handler) AddFavorite(c *gin.Context) {
	uid, okU := middleware.GetUserID(c)
	if !okU {
		handleErr(c, domain.ErrUnauthorized)
		return
	}
	jobID, err := strconv.ParseInt(c.Param("jobId"), 10, 64)
	if err != nil || jobID <= 0 {
		handleErr(c, domain.NewAppError(http.StatusBadRequest, "INVALID_ID", "鏃犳晥鐨勫矖浣?ID"))
		return
	}
	if err := h.repo.AddFavorite(c.Request.Context(), uid, jobID); err != nil {
		handleErr(c, err)
		return
	}
	ok(c, gin.H{"favorited": true})
}

func (h *PRDv1Handler) RemoveFavorite(c *gin.Context) {
	uid, okU := middleware.GetUserID(c)
	if !okU {
		handleErr(c, domain.ErrUnauthorized)
		return
	}
	jobID, err := strconv.ParseInt(c.Param("jobId"), 10, 64)
	if err != nil || jobID <= 0 {
		handleErr(c, domain.NewAppError(http.StatusBadRequest, "INVALID_ID", "鏃犳晥鐨勫矖浣?ID"))
		return
	}
	if err := h.repo.RemoveFavorite(c.Request.Context(), uid, jobID); err != nil {
		handleErr(c, err)
		return
	}
	ok(c, gin.H{"favorited": false})
}
