package bot

import (
	"context"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func stepStart(_ context.Context, c *Ctx, msg *tgbotapi.Message, userID int64, _ map[string]any) error {
	c.Save(userID, StateAwaitingFrom, map[string]any{})
	c.Send(msg.Chat.ID, "Hi! I'll help you find a route. Where are you starting from?")
	return nil
}
