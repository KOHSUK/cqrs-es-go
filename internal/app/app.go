package app

import (
	"github.com/kohsuk/cqrs-es-go/internal/service"
	"github.com/kohsuk/cqrs-es-go/internal/system"
)

type App struct {
	*system.System
	modules []service.Module
}

func NewApp(system *system.System, modules ...service.Module) *App {
	return &App{
		System:  system,
		modules: modules,
	}
}

func (a *App) StartupModules() error {
	for _, module := range a.modules {
		if err := module.Startup(a.Waiter().Context(), a.System); err != nil {
			return err
		}
	}
	return nil
}
