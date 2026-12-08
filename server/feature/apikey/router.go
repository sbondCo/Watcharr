package apikey

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/sbondCo/Watcharr/database/entity"
	"github.com/sbondCo/Watcharr/domain"
	"github.com/sbondCo/Watcharr/feature/auth/authmiddleware"
	"github.com/sbondCo/Watcharr/feature/user/usermiddleware"
	"github.com/sbondCo/Watcharr/router"
)

type Router struct {
	br      *router.BaseRouter
	service *Service
}

func NewRouter(br *router.BaseRouter, service *Service) *Router {
	return &Router{
		br,
		service,
	}
}

// These routes don't allow api keys, so they can only be
// used with a user token (a key can't make more keys).
func (r *Router) AddRoutes() {
	k := r.br.Router.Group("/apikey").Use(authmiddleware.AuthRequired(r.br.Cfg))

	// Get our api keys.
	// Allowed without PERM_API_KEYS, so users can still see
	// (and remove) their keys after an admin takes it away.
	k.GET("", r.GetApiKeys)
	// Create an api key
	k.POST("",
		usermiddleware.WithUser(r.br.DB),
		authmiddleware.PermRequired(entity.PERM_API_KEYS),
		r.CreateApiKey)
	// Delete an api key
	k.DELETE(":id", r.DeleteApiKey)
}

func (r *Router) GetApiKeys(c *gin.Context) {
	userId := c.MustGet("userId").(uint)
	keys, err := r.service.GetAll(userId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, router.ErrorResponse{Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, keys)
}

func (r *Router) CreateApiKey(c *gin.Context) {
	userId := c.MustGet("userId").(uint)
	var kr domain.ApiKeyCreateRequest
	if err := c.ShouldBindJSON(&kr); err != nil {
		c.JSON(http.StatusBadRequest, router.ErrorResponse{Error: "name (at most 100 characters) and scopes are required"})
		return
	}
	key, err := r.service.Create(userId, kr.Name, kr.Scopes)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, ErrNoName) || errors.Is(err, ErrScopes) {
			status = http.StatusBadRequest
		}
		c.JSON(status, router.ErrorResponse{Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, key)
}

func (r *Router) DeleteApiKey(c *gin.Context) {
	userId := c.MustGet("userId").(uint)
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, router.ErrorResponse{Error: "invalid id"})
		return
	}
	if err := r.service.Delete(userId, uint(id)); err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, ErrNotExist) {
			status = http.StatusNotFound
		}
		c.JSON(status, router.ErrorResponse{Error: err.Error()})
		return
	}
	c.Status(http.StatusOK)
}
