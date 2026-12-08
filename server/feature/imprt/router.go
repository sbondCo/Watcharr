package imprt

import (
	"archive/zip"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sbondCo/Watcharr/domain"
	"github.com/sbondCo/Watcharr/feature/auth/authmiddleware"
	"github.com/sbondCo/Watcharr/router"
	"github.com/sbondCo/Watcharr/util"
)

type Router struct {
	br           *router.BaseRouter
	service      *Service
	traktService *TraktService
}

func NewRouter(br *router.BaseRouter, service *Service, traktService *TraktService) *Router {
	return &Router{
		br,
		service,
		traktService,
	}
}

func (r *Router) AddRoutes() {
	imprt := r.br.Router.Group("/import").Use(authmiddleware.AuthRequired(r.br.Cfg))

	imprt.POST("", r.ImportContent)
	imprt.POST("/trakt", r.ImportTrakt)
}

// Import content (the client handle processing data and sends it to us in a uniform way).
func (r *Router) ImportContent(c *gin.Context) {
	userId := c.MustGet("userId").(uint)
	var ar domain.ImportRequest
	err := c.ShouldBindJSON(&ar)
	if err == nil {
		response, err := r.service.ImportContent(userId, ar)
		if err != nil {
			c.JSON(http.StatusBadRequest, router.ErrorResponse{Error: err.Error()})
			return
		}
		c.JSON(http.StatusOK, response)
		return
	}
	c.AbortWithStatusJSON(http.StatusBadRequest, router.ErrorResponse{Error: err.Error()})
}

// Import Trakt.
func (r *Router) ImportTrakt(c *gin.Context) {
	maxUploadSize := 50 * util.Mebibyte // *shrug* don't think anyones export should be bigger?
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxUploadSize)

	userId := c.MustGet("userId").(uint)

	fh, err := c.FormFile("zip")
	if err != nil {
		slog.Error("ImportTrakt: Failed to get file!", "error", err)
		if _, ok := err.(*http.MaxBytesError); ok {
			c.JSON(http.StatusBadRequest, router.ErrorResponse{
				Error: fmt.Sprintf("file too big (max: %d mib)", maxUploadSize),
			})
			return
		}
		c.JSON(http.StatusBadRequest, router.ErrorResponse{Error: "couldn't get file"})
		return
	}
	f, err := fh.Open()
	if err != nil {
		slog.Error("ImportTrakt: Failed to open file!", "error", err)
		c.JSON(http.StatusBadRequest, router.ErrorResponse{Error: "couldn't get file"})
		return
	}
	defer f.Close()

	zr, err := zip.NewReader(f, fh.Size)
	if err != nil {
		slog.Error("ImportTrakt: zip reader failed!", "error", err)
		c.JSON(http.StatusBadRequest, router.ErrorResponse{Error: "invalid file"})
		return
	}

	response, err := r.traktService.TraktImportWatched(userId, zr)
	if err != nil {
		c.JSON(http.StatusForbidden, router.ErrorResponse{Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, response)
}
