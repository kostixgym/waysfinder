package bot

import (
	"context"
	"fmt"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func stepTo(ctx context.Context, c *Ctx, msg *tgbotapi.Message, userID int64, data map[string]any) error {
	city, ok := resolveCity(ctx, c, msg)
	if !ok {
		return nil
	}
	data[KeyToCode] = city.Code
	data[KeyToTitle] = city.Title
	c.Save(userID, StateAwaitingDate, data)
	c.Send(msg.Chat.ID, fmt.Sprintf("To: %s\nWhen? Send the date in YYYY-MM-DD format.", city.Title))
	return nil
}
