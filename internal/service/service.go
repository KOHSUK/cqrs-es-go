package service

import (
	"context"
	"net/http"

	"github.com/kohsuk/cqrs-es-go/internal/config"
	"github.com/kohsuk/cqrs-es-go/internal/waiter"
	"gorm.io/gorm"
)

type Service interface {
	Config() config.AppConfig
	InitDB(serivceName string) error
	DB(serviceName string) *gorm.DB
	Mux() *http.ServeMux
	Waiter() waiter.Waiter
}

type Module interface {
	Startup(context.Context, Service) error
}
