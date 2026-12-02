package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"shizonotes-be/internal/apperrors"
	"shizonotes-be/internal/config"
	"shizonotes-be/internal/handler/echoapi"
	"shizonotes-be/internal/service"
	"syscall"
	"time"

	"github.com/labstack/echo/v5"
)

func main() {

	// ⚙️⚙️⚙️ act 0: read configuration, spawn config holder
	configPointer, err := config.Load()
	if err != nil {
		if errors.Is(err, apperrors.ErrConfigFileNotFound) {
			fmt.Println("No .env file found, abort . . .")
			panic(err)
		} else {
			fmt.Printf("Unknown error: %v\n", err)
			panic(err)
		}
	}
	// ⚙️⚙️⚙️ CONFIG

	// ☝️☝️☝️ act 1: spawn everything we control from the MAIN
	echoPointer := echo.New()
	svcPointer := service.NewMainService() // here we put repo btw... // TODO get to the repo
	// ☝️☝️☝️ direct access from the main: infastructure

	// 🚪🚪🚪 act 3: spawn rest api handler
	// ATTENTION! DI starts from here
	handler := echoapi.NewHandler(configPointer, echoPointer, svcPointer)
	// setup routes
	handler.SetupEcho(echoPointer)
	// echo  here middleware?
	// e.Use(middleware.Logger())
	// e.Use(middleware.Recover())
	// 🚪🚪🚪 handler

	// 🚀🚀🚀 act 999: start + graceful shutdown!
	// listen to signals from OS DIRECTLY using NotifyContext
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// echo special starting config so graceful shutdown works
	sc := echo.StartConfig{
		Address:         configPointer.Address,
		GracefulTimeout: 5 * time.Second, // seconds to wait for conenctions to close on them selves
	}

	// Start BLOCKS on its own + listens to the signal from OS (os.Interrup, etc.)
	if err := sc.Start(ctx, echoPointer); err != nil {
		// e.Logger.Error("dua lipa", "error", err)
		fmt.Printf("STARTUP FAILED: %v\n", err)
	}
	// 🚀🚀🚀 BLOCKING. server is working now

}
