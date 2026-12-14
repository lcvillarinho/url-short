// Package app wires the application together.
package app

import (
	"fmt"
	"strings"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/labstack/gommon/log"

	"github.com/example/url-short/internal/handler"
	"github.com/example/url-short/internal/repository"
	"github.com/example/url-short/internal/service"
)

// Config holds runtime configuration.
type Config struct {
	Port    string
	BaseURL string
	DBPath  string
}

// App bundles the echo server and the repository.
type App struct {
	Echo *echo.Echo
	Repo *repository.SQLite
}

// New builds the Echo instance with all routes and middleware.
func New(cfg Config) (*App, error) {
	dbPath := strings.TrimSpace(cfg.DBPath)
	if dbPath == "" {
		return nil, fmt.Errorf("app: db path must not be empty")
	}
	baseURL := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if baseURL == "" {
		return nil, fmt.Errorf("app: base URL must not be empty")
	}
	repo, err := repository.Open(dbPath)
	if err != nil {
		return nil, fmt.Errorf("app: %w", err)
	}
	svc := service.New(repo)
	h := handler.New(svc, baseURL)

	e := echo.New()
	e.HideBanner = true
	e.HidePort = true
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Logger.SetLevel(log.WARN)

	e.POST("/api/links", h.CreateLink)
	e.GET("/api/links/:code", h.GetLink)
	e.GET("/:code", h.Redirect)

	return &App{Echo: e, Repo: repo}, nil
}

// Close closes the repository.
func (a *App) Close() error {
	return a.Repo.Close()
}
