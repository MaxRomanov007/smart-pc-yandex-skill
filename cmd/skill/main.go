package main

import (
	"context"
	"os"
	"os/signal"
	"smart-pc-yandex-skill/internal/config"
	httpServer "smart-pc-yandex-skill/internal/http-server"
	"smart-pc-yandex-skill/internal/lib/logger"
	"smart-pc-yandex-skill/internal/mqtt"
	pcsService "smart-pc-yandex-skill/internal/services/pcs"
	"syscall"

	"github.com/MaxRomanov007/smart-pc-go-lib/logger/sl"
	"github.com/MaxRomanov007/smart-pc-go-lib/waitable"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	cfg := config.MustLoad()
	log := logger.MustSetupLogger(cfg.Env)
	log.Debug("debug messages enabled")

	pcs := pcsService.New(cfg.PcService.BaseURL)

	conn, err := mqtt.New(ctx, log, cfg.MQTT)
	if err != nil {
		log.Error("failed to create mqtt connection", sl.Err(err))
		os.Exit(1)
	}

	srv := httpServer.New(log, cfg.HTTPServer, pcs, conn)
	go func() {
		if err := srv.Run(ctx); err != nil {
			log.Error("http server error", sl.Err(err))
			os.Exit(1)
		}
	}()

	waitable.WaitAll(srv, conn)
}
