package tag

import (
	"log/slog"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/sbondCo/Watcharr/database/entity"
	"github.com/sbondCo/Watcharr/domain"
	"github.com/sbondCo/Watcharr/feature/auth/authmiddleware"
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

func (r *Router) AddRoutes() {
	// Auth is added per route, since some routes accept api keys.
	tag := r.br.Router.Group("/tag")
	auth := authmiddleware.AuthRequired(r.br.Cfg)
	authRead := authmiddleware.ApiKeyOrAuthRequired(r.br.Cfg, r.br.DB, entity.APIKEY_SCOPE_TAG_READ)

	tag.GET("", authRead, r.GetTags)
	tag.GET(":id", authRead, r.GetTag)
	tag.POST("", auth, r.CreateTag)
	tag.PUT(":id", auth, r.UpdateTag)
	tag.DELETE(":id", auth, r.DeleteTag)
}

// Get all of our tags.
func (r *Router) GetTags(c *gin.Context) {
	userId := c.MustGet("userId").(uint)
	tags, err := r.service.GetTags(userId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, router.ErrorResponse{Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, tags)
}

// Get a tag details.
func (r *Router) GetTag(c *gin.Context) {
	userId := c.MustGet("userId").(uint)
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		slog.Error("getTag route failed to convert id param to int", "error", err)
		c.JSON(http.StatusBadRequest, router.ErrorResponse{Error: "invalid id"})
		return
	}
	tags, err := r.service.GetTag(userId, uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, router.ErrorResponse{Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, tags)
}

// Create a tag.
func (r *Router) CreateTag(c *gin.Context) {
	userId := c.MustGet("userId").(uint)
	var tr domain.TagAddRequest
	err := c.ShouldBindJSON(&tr)
	if err == nil {
		response, err := r.service.Add(userId, tr)
		if err != nil {
			c.JSON(http.StatusInternalServerError, router.ErrorResponse{Error: err.Error()})
			return
		}
		c.JSON(http.StatusOK, response)
		return
	}
	c.AbortWithStatusJSON(http.StatusBadRequest, router.ErrorResponse{Error: err.Error()})
}

func (r *Router) UpdateTag(c *gin.Context) {
	userId := c.MustGet("userId").(uint)
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.Status(400)
		slog.Error("tag update rote: failed to process tag id.", "error", err.Error(), "id", c.Param("id"))
		return
	}
	var tr domain.TagAddRequest
	err = c.ShouldBindJSON(&tr)
	if err == nil {
		err := r.service.Update(userId, uint(id), tr)
		if err != nil {
			c.JSON(http.StatusInternalServerError, router.ErrorResponse{Error: err.Error()})
			return
		}
		c.Status(http.StatusOK)
		return
	}
	c.AbortWithStatusJSON(http.StatusBadRequest, router.ErrorResponse{Error: err.Error()})
}

func (r *Router) DeleteTag(c *gin.Context) {
	userId := c.MustGet("userId").(uint)
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.Status(400)
		slog.Error("tag delete rote: failed to process tag id.", "error", err.Error(), "id", c.Param("id"))
		return
	}
	err = r.service.Delete(userId, uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, router.ErrorResponse{Error: err.Error()})
		return
	}
	c.Status(http.StatusOK)
}
