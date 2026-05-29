package app

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"sync"
	"syscall"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/kostixgym/waysfinder/internal/bot"
	"github.com/kostixgym/waysfinder/internal/cache"
	"github.com/kostixgym/waysfinder/internal/routes"
	"github.com/kostixgym/waysfinder/internal/stations"
	"github.com/kostixgym/waysfinder/internal/users"
	"github.com/kostixgym/waysfinder/internal/yandex"
)

func Run(args []string) error {

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	cmd := "serve"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "serve":
		return serve(ctx)
	case "refresh-stations":
		return refresh(ctx)
	default:
		return fmt.Errorf("unknown command: %s", cmd)
	}
}

func serve(ctx context.Context) error {
	token := mustEnv("TELEGRAM_TOKEN")
	apiKey := mustEnv("YANDEX_API_KEY")
	dsn := mustEnv("POSTGRES_DSN")
	redisAddr := mustEnv("REDIS_ADDR")

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return fmt.Errorf("pgxpool: %w", err)
	}
	defer pool.Close()

	c := cache.New(redisAddr)
	defer c.Close()
	if err := c.Ping(ctx); err != nil {
		return fmt.Errorf("redis ping: %w", err)
	}

	api, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		return fmt.Errorf("telegram: %w", err)
	}
	fmt.Println("telegram authorized:", api.Self.UserName)

	svc := routes.New(yandex.New(apiKey), c, stations.NewRepo(pool))
	b := bot.New(api, users.New(pool), svc)

	u := tgbotapi.NewUpdate(0)
	u.Timeout = 30
	updates := api.GetUpdatesChan(u)

	var wg sync.WaitGroup

	fmt.Println("bot polling started")
	for {
		select {
		case <-ctx.Done():
			api.StopReceivingUpdates()
			wg.Wait()
			return nil
		case upd, ok := <-updates:
			if !ok {
				wg.Wait()
				return nil
			}
			wg.Add(1)
			go func() {
				defer wg.Done()
				b.Handle(ctx, upd)
			}()
		}
	}
}

func refresh(ctx context.Context) error {
	apiKey := mustEnv("YANDEX_API_KEY")
	dsn := mustEnv("POSTGRES_DSN")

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
