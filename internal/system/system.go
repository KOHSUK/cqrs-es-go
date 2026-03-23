package system

import (
	"context"
	"fmt"
	"net/http"

	"github.com/kohsuk/cqrs-es-go/internal/config"
	"github.com/kohsuk/cqrs-es-go/internal/logger"
	"github.com/kohsuk/cqrs-es-go/internal/waiter"
	"golang.org/x/net/http2"
	"golang.org/x/net/http2/h2c"
	"golang.org/x/sync/errgroup"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type System struct {
	cfg    config.AppConfig
	dbs    map[string]*gorm.DB
	mux    *http.ServeMux
	waiter waiter.Waiter
}

func NewSystem(cfg config.AppConfig) (*System, error) {
	s := &System{cfg: cfg, dbs: make(map[string]*gorm.DB)}
	s.initWaiter()
	s.initLogger()
	s.initMux()

	return s, nil
}

func (s *System) Config() config.AppConfig {
	return s.cfg
}

func (s *System) DB(serviceName string) *gorm.DB {
	if db, ok := s.dbs[serviceName]; ok {
		return db
	}
	return nil
}

func (s *System) InitDB(serviceName string) error {
	// initialize db with schema
	dns := fmt.Sprintf("%s search_path=%s", s.cfg.PG.Conn, serviceName)
	db, err := gorm.Open(postgres.Open(dns), &gorm.Config{})
	if err != nil {
		return err
	}
	s.dbs[serviceName] = db
	return nil
}

func (s *System) DBs() map[string]*gorm.DB {
	return s.dbs
}

func (s *System) Mux() *http.ServeMux {
	return s.mux
}

func (s *System) Waiter() waiter.Waiter {
	return s.waiter
}

func (s *System) WaitForServer(ctx context.Context) error {
	webServer := &http.Server{
		Addr:    s.cfg.Web.Address(),
		Handler: h2c.NewHandler(s.mux, &http2.Server{}),
	}

	group, gCtx := errgroup.WithContext(ctx)
	group.Go(func() error {
		fmt.Printf("web server started; listening at %s;%s\n", s.cfg.Web.Host, s.cfg.Web.Port)
		defer fmt.Println("web server stopped")
		if err := webServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			return err
		}
		return nil
	})
	group.Go(func() error {
		<-gCtx.Done()
		fmt.Println("web server to be shutdown")
		ctx, cancel := context.WithTimeout(context.Background(), s.cfg.ShutdownTimeout)
		defer cancel()
		if err := webServer.Shutdown(ctx); err != nil {
			return err
		}
		return nil
	})

	return group.Wait()
}

func (s *System) initWaiter() {
	s.waiter = waiter.New(waiter.CatchSignals())
}

func (s *System) initMux() {
	s.mux = http.NewServeMux()
}

func (s System) initLogger() {
	logger.InitLogger()
}
