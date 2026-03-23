package main

import (
	"fmt"
	"os"

	"github.com/kohsuk/cqrs-es-go/internal/app"
	"github.com/kohsuk/cqrs-es-go/internal/config"
	"github.com/kohsuk/cqrs-es-go/internal/service"
	"github.com/kohsuk/cqrs-es-go/internal/system"
	usersCommand "github.com/kohsuk/cqrs-es-go/users/command"
	"gorm.io/gorm"
)

func main() {
	if err := run(); err != nil {
		fmt.Println(err.Error())
		os.Exit(1)
	}
}

func run() (err error) {
	var cfg config.AppConfig
	cfg, err = config.InitConfig()
	if err != nil {
		return err
	}

	s, err := system.NewSystem(cfg)
	if err != nil {
		return err
	}

	a := app.NewApp(
		s,
		[]service.Module{
			&usersCommand.Module{},
		}...,
	)

	defer func(dbs map[string]*gorm.DB) {
		for _, db := range dbs {
			dbInstance, err := db.DB()
			if err != nil {
				fmt.Println("error getting db instance:", err)
				continue
			}
			if err := dbInstance.Close(); err != nil {
				fmt.Println("error closing database:", err)
			}
		}
	}(a.DBs())

	if err := a.StartupModules(); err != nil {
		return err
	}

	a.Waiter().Add(
		a.WaitForServer,
	)

	return a.Waiter().Wait()
}
