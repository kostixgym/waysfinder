package bot

import (
	"context"
	"fmt"
	"os"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"github.com/kostaasinskij/waysfinder/internal/repository"
	"github.com/kostaasinskij/waysfinder/internal/routes"
)

type Step func(ctx context.Context, c *Ctx, msg *tgbotapi.Message, userID int64, data map[string]any) error

type Ctx struct {
	API    *tgbotapi.BotAPI
	Repo   *repository.Repo
	Routes *routes.Service
}

func (c *Ctx) Send(chatID int64, text string) {
	if _, err := c.API.Send(tgbotapi.NewMessage(chatID, text)); err != nil {
		fmt.Fprintln(os.Stderr, "send:", err)
	}
}

func (c *Ctx) Save(userID int64, state string, data map[string]any) {
	if err := c.Repo.SaveState(context.Background(), userID, state, data); err != nil {
		fmt.Fprintln(os.Stderr, "save state:", err)
	}
}
