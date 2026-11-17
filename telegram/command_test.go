package telegram

import (
	"context"
	"strings"
	"sync"
	"testing"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

func TestMatchCommandMessage(t *testing.T) {
	msg := func(text string) *models.Message { return &models.Message{Text: text} }
	tests := []struct {
		name    string
		message *models.Message
		command string
		want    bool
	}{
		{"exact match", msg("/start"), "start", true},
		{"with args", msg("/start arg1 arg2"), "start", true},
		{"with @bot suffix", msg("/start@MyBot"), "start", true},
		{"with @bot suffix and args", msg("/start@MyBot hello"), "start", true},
		{"command followed by newline", msg("/start\nsecond line"), "start", true},
		{"command followed by CRLF", msg("/start\r\nsecond line"), "start", true},
		{"@bot suffix followed by CRLF", msg("/start@MyBot\r\nhello"), "start", true},
		{"bare @ suffix without username", msg("/start@"), "start", false},
		{"bare @ suffix followed by args", msg("/start@ hello"), "start", false},
		{"prefix does not match", msg("/startup"), "start", false},
		{"command in the middle does not match", msg("hello /start"), "start", false},
		{"missing slash", msg("start"), "start", false},
		{"other command", msg("/stop"), "start", false},
		// A command carrying another bot's @suffix still reaches the registry;
		// NewGroupMessageFilterMiddleware is responsible for dropping it in group
		// chats (the bot cannot know its own username without a GetMe call).
		{"cross-bot suffix reaches registry", msg("/help@OtherBot"), "help", true},
		{"nil message", nil, "start", false},
		{"registered command keeps slash", msg("/start"), "/start", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			text := "<nil>"
			if tt.message != nil {
				text = tt.message.Text
			}
			if got := matchCommandMessage(tt.message, tt.command); got != tt.want {
				t.Errorf("matchCommandMessage(%q, %q) = %v, want %v", text, tt.command, got, tt.want)
			}
		})
	}
}

func TestBindCommandOfflineRouting(t *testing.T) {
	// Full routing integration. bot.WithSkipGetMe avoids the network call and
	// bot.WithNotAsyncHandlers makes ProcessUpdate run synchronously.
	ctx := context.Background()
	app, err := NewApp(
		Config{Token: "123:abc"},
		AppendBotOptions(bot.WithNotAsyncHandlers()),
		WithDeleteWebhookOnStart(false),
	)
	if err != nil {
		t.Fatalf("NewApp: %v", err)
	}

	var mu sync.Mutex
	var fired []string
	app.BindCommand("start", func(ctx context.Context, update *Update) error {
		mu.Lock()
		fired = append(fired, update.Message.Text)
		mu.Unlock()
		return nil
	})

	for _, text := range []string{"/start", "/startup", "hello /start", "/start@MyBot", "/stop"} {
		app.bot.ProcessUpdate(ctx, &models.Update{
			ID:      int64(len(fired) + 1),
			Message: &models.Message{Text: text},
		})
	}

	mu.Lock()
	got := append([]string(nil), fired...)
	mu.Unlock()

	want := []string{"/start", "/start@MyBot"}
	if len(got) != len(want) {
		t.Fatalf("fired = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("fired = %v, want %v", got, want)
		}
	}
}

func TestBindRoute(t *testing.T) {
	newOfflineApp := func(t *testing.T) *Bot {
		t.Helper()
		app, err := NewApp(
			Config{Token: "123:abc"},
			AppendBotOptions(bot.WithNotAsyncHandlers()),
			WithDeleteWebhookOnStart(false),
		)
		if err != nil {
			t.Fatalf("NewApp: %v", err)
		}
		return app
	}

	t.Run("skips nil metadata and empty routes and binds command and callback", func(t *testing.T) {
		app := newOfflineApp(t)
		var fired []string
		routes := RouteMap{
			"op.start": func(ctx context.Context, update *Update) error {
				if update.Message != nil {
					fired = append(fired, "cmd:"+update.Message.Text)
				}
				if update.CallbackQuery != nil {
					fired = append(fired, "cb:"+update.CallbackQuery.Data)
				}
				return nil
			},
			// "op.empty" has no handler in routes, which is valid because it has
			// neither Command nor CallbackQuery.
		}
		extra := func(op string) *MethodExtraData {
			switch op {
			case "op.start":
				return &MethodExtraData{Command: "start", CallbackQuery: "menu"}
			case "op.empty":
				return &MethodExtraData{}
			case "op.nil":
				return nil
			default:
				return nil
			}
		}

		app.BindRoute(routes, extra, []string{"op.nil", "op.empty", "op.start"})

		ctx := context.Background()
		app.API().ProcessUpdate(ctx, &models.Update{ID: 1, Message: &models.Message{Text: "/start"}})
		app.API().ProcessUpdate(ctx, &models.Update{ID: 2, CallbackQuery: &models.CallbackQuery{ID: "cq1", Data: "menu:1"}})

		want := []string{"cmd:/start", "cb:menu:1"}
		if len(fired) != len(want) || fired[0] != want[0] || fired[1] != want[1] {
			t.Fatalf("fired = %v, want %v", fired, want)
		}
	})

	for _, tt := range []struct {
		name string
		info *MethodExtraData
	}{
		{name: "command with nil handler panics", info: &MethodExtraData{Command: "start"}},
		{name: "callback with nil handler panics", info: &MethodExtraData{CallbackQuery: "menu"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			app := newOfflineApp(t)
			defer func() {
				r := recover()
				if r == nil {
					t.Fatal("expected BindRoute to panic on nil handler")
				}
				msg, ok := r.(string)
				if !ok || !strings.Contains(msg, "op.missing") {
					t.Fatalf("unexpected panic value: %v", r)
				}
			}()
			app.BindRoute(
				RouteMap{},
				func(op string) *MethodExtraData { return tt.info },
				[]string{"op.missing"},
			)
		})
	}
}
