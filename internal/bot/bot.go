package bot

import (
	"context"
	"fmt"
	"os"
	"runtime/debug"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"github.com/kostixgym/waysfinder/internal/dialog"
	"github.com/kostixgym/waysfinder/internal/routes"
	"github.com/kostixgym/waysfinder/internal/users"
)

type Step func(ctx context.Context, c *Ctx, msg *tgbotapi.Message, userID int64, data dialog.Data) error

type Ctx struct {
	api    *tgbotapi.BotAPI
	users  *users.Storage
	routes *routes.Service
}

func (c *Ctx) Send(chatID int64, text string) {
	if _, err := c.api.Send(tgbotapi.NewMessage(chatID, text)); err != nil {
		fmt.Fprintln(os.Stderr, "send:", err)
	}
}

func (c *Ctx) Save(ctx context.Context, userID int64, state string, data dialog.Data) {
	if err := c.users.SaveState(ctx, userID, state, data); err != nil {
		fmt.Fprintln(os.Stderr, "save state:", err)
	}
}

func (c *Ctx) Search(ctx context.Context, req *routes.SearchRequest) (*routes.SearchResponse, error) {
	return c.routes.Search(ctx, req)
}

func (c *Ctx) ResolveCity(ctx context.Context, query string) (*routes.CityCandidate, bool) {
	resp, err := c.routes.ResolveCity(ctx, &routes.ResolveCityRequest{Query: query})
	if err != nil || len(resp.Candidates) == 0 {
		return nil, false
	}
	return resp.Candidates[0], true
}

type Bot struct {
	ctx     *Ctx
	slash   map[string]Step
	byState map[string]Step
}

func New(api *tgbotapi.BotAPI, user *users.Storage, svc *routes.Service) *Bot {
	c := &Ctx{api: api, users: user, routes: svc}
	return &Bot{
		ctx: c,
		slash: map[string]Step{
			"start": stepStart,
		},
		byState: map[string]Step{
			dialog.StateAwaitingFrom: stepFrom,
			dialog.StateAwaitingTo:   stepTo,
			dialog.StateAwaitingDate: stepDate,
		},
	}
}

func (b *Bot) Handle(ctx context.Context, upd tgbotapi.Update) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Fprintf(os.Stderr, "panic: %v\n%s\n", r, debug.Stack())
		}
	}()

	if upd.Message == nil {
		return
	}
	msg := upd.Message

	if msg.From == nil {
		return
	}

	userID, err := b.ctx.users.EnsureUser(ctx, msg.From.ID, msg.From.UserName)
	if err != nil {
		fmt.Fprintln(os.Stderr, "ensure user:", err)
		return
	}

	state, err := b.ctx.users.GetState(ctx, userID)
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
