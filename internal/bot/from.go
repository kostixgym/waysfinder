package bot

import (
	"context"
	"fmt"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func stepFrom(ctx context.Context, c *Ctx, msg *tgbotapi.Message, userID int64, data map[string]any) error {
	city, ok := resolveCity(ctx, c, msg)
	if !ok {
		return nil
	}
	data[KeyFromCode] = city.Code
	data[KeyFromTitle] = city.Title
	c.Save(userID, StateAwaitingTo, data)
	c.Send(msg.Chat.ID, fmt.Sprintf("From: %s\nWhere to?", city.Title))
	return nil
}
