package bot

import (
	"context"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"github.com/kostaasinskij/waysfinder/internal/routes"
)

func resolveCity(ctx context.Context, c *Ctx, msg *tgbotapi.Message) (*routes.CityCandidate, bool) {
	resp, err := c.Routes.ResolveCity(ctx, &routes.ResolveCityRequest{Query: msg.Text})
	if err != nil || len(resp.Candidates) == 0 {
		c.Send(msg.Chat.ID, "City not found. Try again.")
		return nil, false
	}
	return resp.Candidates[0], true
}
