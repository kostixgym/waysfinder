package bot

import (
	"context"
	"fmt"
	"os"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"github.com/kostaasinskij/waysfinder/internal/repository"
	"github.com/kostaasinskij/waysfinder/internal/routes"
)

type Bot struct {
	ctx     *Ctx
	slash   map[string]Step
	byState map[string]Step
}

func New(api *tgbotapi.BotAPI, r *repository.Repo, svc *routes.Service) *Bot {
	c := &Ctx{API: api, Repo: r, Routes: svc}
	return &Bot{
		ctx: c,
		slash: map[string]Step{
			"start": stepStart,
		},
		byState: map[string]Step{
			StateAwaitingFrom: stepFrom,
			StateAwaitingTo:   stepTo,
			StateAwaitingDate: stepDate,
		},
	}
}

func (b *Bot) Handle(ctx context.Context, upd tgbotapi.Update) {
	if upd.Message == nil {
		return
	}
	msg := upd.Message

	userID, err := b.ctx.Repo.EnsureUser(ctx, msg.From.ID, msg.From.UserName)
	if err != nil {
		fmt.Fprintln(os.Stderr, "ensure user:", err)
		return
	}

	state, err := b.ctx.Repo.GetState(ctx, userID)
	if err != nil {
		fmt.Fprintln(os.Stderr, "get state:", err)
		return
	}

	step := b.choose(msg, state.State)
	if step == nil {
		b.ctx.Send(msg.Chat.ID, "Send /start to begin a search.")
		return
	}
	if err := step(ctx, b.ctx, msg, userID, state.Data); err != nil {
		fmt.Fprintln(os.Stderr, "step:", err)
	}
}

func (b *Bot) choose(msg *tgbotapi.Message, state string) Step {
	if msg.IsCommand() {
		return b.slash[msg.Command()]
	}
	return b.byState[state]
}
