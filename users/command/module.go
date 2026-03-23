package command

import (
	"context"

	"github.com/kohsuk/cqrs-es-go/internal/service"
)

type Module struct{}

func (Module) Startup(ctx context.Context, service service.Service) (err error) {
	return nil
}
