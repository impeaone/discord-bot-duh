package app

import (
	"BotDuh/config"
	"BotDuh/internal/repository/sqlite"
	"BotDuh/internal/service/aicontext"
	"BotDuh/internal/service/nicknames"
	"BotDuh/internal/service/openrouter"
	"BotDuh/internal/transport/commands"
	"BotDuh/internal/transport/handlers"
	"BotDuh/migraiton"
	"BotDuh/pkg/closer"
	sqliteConn "BotDuh/pkg/sqlite"
	"BotDuh/pkg/tools"
	"context"
	"errors"
	"fmt"
	"github.com/bwmarrin/discordgo"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"
)

const NePridumalGuildID = "537698381527777300"
const DefaultShutdownTimer = 30 * time.Second

type App struct {
	logger *slog.Logger
	bot    *discordgo.Session
	closer *closer.Closer
}

func NewApp(ctx context.Context) *App {
	cfg, ok := ctx.Value("config").(*config.Config)
	if !ok {
		log.Println("No config found in context")
		return nil
	}
	logger, ok := ctx.Value("logger").(*slog.Logger)
	if !ok {
		log.Println("No logger found in context")
		return nil
	}

	Closer := closer.NewCloser(logger)

	bot, err := discordgo.New("Bot " + cfg.BotToken)
	if err != nil {
		logger.Error("error creating Discord session", "error", err, "place", tools.GetPlace())
		return nil
	}
	Closer.AddFuncWithErr("bot", bot.Close)

	// Подключение к sqlite базе данных
	conn, err := sqliteConn.GetSqliteConnection(cfg.DatabaseFile)
	if err != nil {
		logger.Error("error getting sqlite connection", "error", err, "place", tools.GetPlace())
		return nil
	}
	// делаем миграции
	if err = migraiton.Migrate(conn); err != nil {
		log.Fatal(err)
	}
	Closer.AddFuncWithErr("sqlite", conn.Close)

	// репозиторий никнеймов сереги
	nicksRepo := sqlite.NewNicknamesRepository(conn)
	messageRepo := sqlite.NewMessagesRepository(conn)

	// сервисы
	aiContextService := aicontext.NewSqliteAIContext(messageRepo)
	aiService := openrouter.NewOpenRouter(cfg.ApiKeys, cfg.OpenRouterAiModel, cfg.SystemPromptText, aiContextService)
	nicknameService := nicknames.NewSergeyNicknamesService(nicksRepo, logger)

	// хендлеры
	handls := handlers.NewHandlers(ctx, aiService, nicknameService, aiContextService)

	bot.AddHandler(handls.SlashCommands)
	bot.AddHandler(handls.MessageCreate)
	bot.AddHandler(handls.BotReady)

	return &App{
		logger: logger,
		bot:    bot,
		closer: Closer,
	}
}

func (app *App) Run(ctx context.Context) error {
	if app == nil {
		app.logger.Warn("app is nil")
		return fmt.Errorf("app is nil")
	}

	err := app.bot.Open()
	if err != nil {
		app.logger.Error("error opening connection", "error", err, "place", tools.GetPlace())
		return err
	}

	_, err = app.bot.ApplicationCommandBulkOverwrite(app.bot.State.User.ID, NePridumalGuildID, commands.BotCommands())
	if err != nil {
		app.logger.Error("error adding command", "error", err, "place", tools.GetPlace())
	}

	app.logger.Info("Bot is now running", "place", tools.GetPlace())

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM, syscall.SIGKILL)

	sig := <-sigChan
	app.logger.Info("Got signal", "signal", sig, "place", tools.GetPlace())

	shutdownCtx, shutdownCancel := context.WithTimeout(ctx, DefaultShutdownTimer)
	defer shutdownCancel()

	if err = app.closer.Close(shutdownCtx); err != nil && !errors.Is(err, context.DeadlineExceeded) {
		app.logger.Error("error closer", "error", err, "place", tools.GetPlace())
		return err
	}

	app.logger.Info("shutdown hook finished", "signal", sig.String(), "place", tools.GetPlace())

	return nil

}

func (app *App) Shutdown(ctx context.Context) error {
	return app.closer.Close(ctx)
}
