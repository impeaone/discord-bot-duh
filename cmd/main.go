package main

import (
	"BotDuh/config"
	"BotDuh/internal/app"
	"BotDuh/pkg/logger"
	"BotDuh/pkg/tools"
	"context"
	"log"
)

func main() {
	ctx := context.Background()

	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal(err)
	}
	if cfg.Validate() != nil {
		log.Fatal(err)
	}

	logFile, logs := logger.NewSlogLogger(cfg.LogLevel)

	ctx = context.WithValue(ctx, "logger", logs)
	ctx = context.WithValue(ctx, "config", cfg)

	application := app.NewApp(ctx)
	if err = application.Run(ctx); err != nil {
		logs.Error("application run failed", "err", err, "place", tools.GetPlace())
		return
	}
	logs.Info("server stopped", "place", tools.GetPlace())
	_ = logFile.Close()
}
