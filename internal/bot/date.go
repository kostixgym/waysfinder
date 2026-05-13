package bot

import (
	"context"
	"strings"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"github.com/kostaasinskij/waysfinder/internal/routes"
)

func stepDate(ctx context.Context, c *Ctx, msg *tgbotapi.Message, userID int64, data map[string]any) error {
	d, err := time.Parse("2006-01-02", strings.TrimSpace(msg.Text))
	if err != nil {
		c.Send(msg.Chat.ID, "Invalid date. Use YYYY-MM-DD, e.g. 2026-05-15.")
		return nil
	}
	if d.Before(time.Now().Truncate(24 * time.Hour)) {
		c.Send(msg.Chat.ID, "That date is in the past. Try another.")
		return nil
	}

	from, _ := data[KeyFromCode].(string)
	to, _ := data[KeyToCode].(string)
	if from == "" || to == "" {
		c.Send(msg.Chat.ID, "Missing data. Send /start to begin again.")
		return nil
	}

	c.Send(msg.Chat.ID, "Searching routes…")
	resp, err := c.Routes.Search(ctx, &routes.SearchRequest{
		From: from, To: to, Date: d.Format("2006-01-02"),
	})
	if err != nil {
		c.Send(msg.Chat.ID, "Search failed. Try again later.")
		return err
	}

	if len(resp.Segments) == 0 {
		c.Send(msg.Chat.ID, "Nothing found. Send /start to try again.")
	} else {
		c.Send(msg.Chat.ID, formatResults(resp.Segments, resp.FromCache))
	}
	c.Save(userID, StateIdle, map[string]any{})
	return nil
}
