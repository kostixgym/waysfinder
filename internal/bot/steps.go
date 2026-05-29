package bot

import (
	"context"
	"fmt"
	"strings"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"github.com/kostixgym/waysfinder/internal/dialog"
	"github.com/kostixgym/waysfinder/internal/routes"
)

const msgCityNotFound = "City not found. Try again."

func stepStart(ctx context.Context, c *Ctx, msg *tgbotapi.Message, userID int64, _ dialog.Data) error {
	c.Save(ctx, userID, dialog.StateAwaitingFrom, dialog.Data{})
	c.Send(msg.Chat.ID, "Hi! I'll help you find a route. Where are you starting from?")
	return nil
}

func stepFrom(ctx context.Context, c *Ctx, msg *tgbotapi.Message, userID int64, data dialog.Data) error {
	city, ok := c.ResolveCity(ctx, msg.Text)
	if !ok {
		c.Send(msg.Chat.ID, msgCityNotFound)
		return nil
	}
	data.FromCode = city.Code
	data.FromTitle = city.Title
	c.Save(ctx, userID, dialog.StateAwaitingTo, data)
	c.Send(msg.Chat.ID, fmt.Sprintf("From: %s\nWhere to?", city.Title))
	return nil
}

func stepTo(ctx context.Context, c *Ctx, msg *tgbotapi.Message, userID int64, data dialog.Data) error {
	city, ok := c.ResolveCity(ctx, msg.Text)
	if !ok {
		c.Send(msg.Chat.ID, msgCityNotFound)
		return nil
	}
	data.ToCode = city.Code
	data.ToTitle = city.Title
	c.Save(ctx, userID, dialog.StateAwaitingDate, data)
	c.Send(msg.Chat.ID, fmt.Sprintf("To: %s\nWhen? Send the date in YYYY-MM-DD format.", city.Title))
	return nil
}

func stepDate(ctx context.Context, c *Ctx, msg *tgbotapi.Message, userID int64, data dialog.Data) error {
	d, err := time.Parse("2006-01-02", strings.TrimSpace(msg.Text))
	if err != nil {
		c.Send(msg.Chat.ID, "Invalid date. Use YYYY-MM-DD, e.g. 2026-05-15.")
		return nil
	}
	if d.Before(time.Now().Truncate(24 * time.Hour)) {
		c.Send(msg.Chat.ID, "That date is in the past. Try another.")
		return nil
	}

	from := data.FromCode
	to := data.ToCode
	if from == "" || to == "" {
		c.Send(msg.Chat.ID, "Missing data. Send /start to begin again.")
		return nil
	}

	c.Send(msg.Chat.ID, "Searching routes…")
	resp, err := c.Search(ctx, &routes.SearchRequest{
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
	c.Save(ctx, userID, dialog.StateIdle, dialog.Data{})
	return nil
}
