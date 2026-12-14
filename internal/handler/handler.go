// Package handler implements the HTTP API.
package handler

import (
	"errors"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"

	"github.com/example/url-short/internal/repository"
	"github.com/example/url-short/internal/service"
)

// Handler holds dependencies for the HTTP handlers.
type Handler struct {
	svc     *service.Service
	baseURL string
}

// New creates a Handler.
func New(svc *service.Service, baseURL string) *Handler {
	return &Handler{svc: svc, baseURL: baseURL}
}

type createRequest struct {
	URL   string `json:"url"`
	Alias string `json:"alias"`
}

type createResponse struct {
	Code      string `json:"code"`
	Alias     string `json:"alias,omitempty"`
	URL       string `json:"url"`
	ShortURL  string `json:"short_url"`
	Clicks    int64  `json:"clicks"`
	CreatedAt string `json:"created_at"`
}

type linkResponse struct {
	Code      string `json:"code"`
	Alias     string `json:"alias,omitempty"`
	URL       string `json:"url"`
	Clicks    int64  `json:"clicks"`
	CreatedAt string `json:"created_at"`
	ShortURL  string `json:"short_url"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func writeError(c echo.Context, status int, msg string) error {
	return c.JSON(status, errorResponse{Error: msg})
}

// CreateLink handles POST /api/links.
func (h *Handler) CreateLink(c echo.Context) error {
	var req createRequest
	if err := c.Bind(&req); err != nil {
		return writeError(c, http.StatusBadRequest, "malformed JSON body")
	}
	res, err := h.svc.Create(service.CreateInput{URL: req.URL, Alias: req.Alias}, h.baseURL)
	if err != nil {
		return h.respondServiceError(c, err)
	}
	return c.JSON(http.StatusCreated, createResponse{
		Code:      res.Code,
		Alias:     res.Alias,
		URL:       res.URL,
		ShortURL:  res.ShortURL,
		Clicks:    res.Clicks,
		CreatedAt: res.CreatedAt,
	})
}

// Redirect handles GET /:code.
func (h *Handler) Redirect(c echo.Context) error {
	code := c.Param("code")
	link, err := h.svc.Redirect(code)
	if err != nil {
		return h.respondServiceError(c, err)
	}
	return c.Redirect(http.StatusFound, link.URL)
}

// GetLink handles GET /api/links/:code.
func (h *Handler) GetLink(c echo.Context) error {
	code := c.Param("code")
	link, err := h.svc.Info(code)
	if err != nil {
		return h.respondServiceError(c, err)
	}
	return c.JSON(http.StatusOK, linkResponse{
		Code:      link.Code,
		Alias:     link.Alias,
		URL:       link.URL,
		Clicks:    link.Clicks,
		CreatedAt: link.CreatedAt.Format(time.RFC3339),
		ShortURL:  h.baseURL + "/" + link.Code,
	})
}

func (h *Handler) respondServiceError(c echo.Context, err error) error {
	switch {
	case errors.Is(err, service.ErrInvalidInput):
		return writeError(c, http.StatusBadRequest, err.Error())
	case errors.Is(err, service.ErrAliasConflict):
		return writeError(c, http.StatusConflict, "alias already in use")
	case errors.Is(err, service.ErrNotFound), errors.Is(err, repository.ErrNotFound):
		return writeError(c, http.StatusNotFound, "link not found")
	default:
		c.Logger().Error("internal error: ", err)
		return writeError(c, http.StatusInternalServerError, "internal server error")
	}
}
