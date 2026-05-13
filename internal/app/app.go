package app

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/kostaasinskij/waysfinder/internal/bot"
	"github.com/kostaasinskij/waysfinder/internal/cache"
	"github.com/kostaasinskij/waysfinder/internal/repository"
	"github.com/kostaasinskij/waysfinder/internal/routes"
	"github.com/kostaasinskij/waysfinder/internal/stations"
	"github.com/kostaasinskij/waysfinder/internal/yandex"
)

func Run(args []string) error {
	cmd := "serve"
	if len(args) > 0 && args[0] != "" && args[0][0] != '-' {
		cmd = args[0]
	}
	switch cmd {
	case "serve":
		return serve()
	case "refresh-stations":
		return refresh()
	}
	return fmt.Errorf("unknown command")
}

func serve() error {
	token := mustEnv("TELEGRAM_TOKEN")
	apiKey := mustEnv("YANDEX_API_KEY")
	dsn := mustEnv("POSTGRES_DSN")
	redisAddr := mustEnv("REDIS_ADDR")

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return fmt.Errorf("pgxpool: %w", err)
	}
	defer pool.Close()

	c := cache.New(redisAddr)
	defer c.Rdb.Close()
	if err := c.Rdb.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("redis ping: %w", err)
	}

	api, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		return fmt.Errorf("telegram: %w", err)
	}
	fmt.Println("telegram authorized:", api.Self.UserName)

	svc := routes.New(yandex.New(apiKey), c, stations.NewRepo(pool))
	b := bot.New(api, repository.New(pool), svc)

	u := tgbotapi.NewUpdate(0)
	u.Timeout = 30
	updates := api.GetUpdatesChan(u)

	fmt.Println("bot polling started")
	for {
		select {
		case <-ctx.Done():
			api.StopReceivingUpdates()
			return nil
		case upd, ok := <-updates:
			if !ok {
				return nil
			}
			go b.Handle(ctx, upd)
		}
	}
}

func refresh() error {
	apiKey := mustEnv("YANDEX_API_KEY")
	dsn := mustEnv("POSTGRES_DSN")

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return fmt.Errorf("pgxpool: %w", err)
	}
	defer pool.Close()

	r := stations.NewRepo(pool)
	if err := stations.Refresh(ctx, yandex.New(apiKey), r); err != nil {
		return err
	}
	n, _ := r.Count(ctx)
	fmt.Println("stations refreshed:", n)
	return nil
}

func mustEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		fmt.Fprintln(os.Stderr, "missing env:", key)
		os.Exit(1)
	}
	return v
}
