package telegram

import (
	"context"
	"testing"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

func TestWithDefaultHandlerIgnoresNil(t *testing.T) {
	ctx := context.Background()

	t.Run("keeps built-in default handler when given nil", func(t *testing.T) {
		app, err := NewApp(
			Config{Token: "123:abc"},
			WithDefaultHandler(nil),
			AppendBotOptions(bot.WithNotAsyncHandlers()),
			WithDeleteWebhookOnStart(false),
		)
		if err != nil {
			t.Fatalf("NewApp: %v", err)
		}
		app.API().ProcessUpdate(ctx, &models.Update{
			ID:      1,
			Message: &models.Message{Text: "unmatched"},
		})
	})

	t.Run("preserves earlier custom handler when given nil", func(t *testing.T) {
		called := false
		app, err := NewApp(
			Config{Token: "123:abc"},
			WithDefaultHandler(func(ctx context.Context, b *bot.Bot, update *models.Update) {
				called = true
			}),
			WithDefaultHandler(nil),
			AppendBotOptions(bot.WithNotAsyncHandlers()),
			WithDeleteWebhookOnStart(false),
		)
		if err != nil {
			t.Fatalf("NewApp: %v", err)
		}
		app.API().ProcessUpdate(ctx, &models.Update{
			ID:      1,
			Message: &models.Message{Text: "unmatched"},
		})
		if !called {
			t.Fatal("earlier default handler was overwritten by nil")
		}
	})
}

func TestWithAuthExtractorIgnoresNil(t *testing.T) {
	ctx := context.Background()

	t.Run("keeps DefaultAuthExtractor when given nil", func(t *testing.T) {
		app, err := NewApp(
			Config{Token: "123:abc"},
			WithAuthExtractor(nil),
			AppendBotOptions(bot.WithNotAsyncHandlers()),
			WithDeleteWebhookOnStart(false),
		)
		if err != nil {
			t.Fatalf("NewApp: %v", err)
		}
		var gotUID int64
		var ok bool
		app.BindCommand("start", func(ctx context.Context, update *Update) error {
			gotUID, ok = AuthUserID(ctx)
			return nil
		})
		app.API().ProcessUpdate(ctx, &models.Update{
			ID:      1,
			Message: &models.Message{Text: "/start", From: &models.User{ID: 99}},
		})
		if !ok || gotUID != 99 {
			t.Fatalf("AuthUserID = (%d, %v), want (99, true)", gotUID, ok)
		}
	})

	t.Run("preserves earlier custom extractor when given nil", func(t *testing.T) {
		app, err := NewApp(
			Config{Token: "123:abc"},
			WithAuthExtractor(func(ctx context.Context, update *Update) (map[string]any, error) {
				return map[string]any{string(AuthUserIDKey): int64(777)}, nil
			}),
			WithAuthExtractor(nil),
			AppendBotOptions(bot.WithNotAsyncHandlers()),
			WithDeleteWebhookOnStart(false),
		)
		if err != nil {
			t.Fatalf("NewApp: %v", err)
		}
		var gotUID int64
		var ok bool
		app.BindCommand("start", func(ctx context.Context, update *Update) error {
			gotUID, ok = AuthUserID(ctx)
			return nil
		})
		app.API().ProcessUpdate(ctx, &models.Update{
			ID:      1,
			Message: &models.Message{Text: "/start", From: &models.User{ID: 99}},
		})
		if !ok || gotUID != 777 {
			t.Fatalf("AuthUserID = (%d, %v), want (777, true)", gotUID, ok)
		}
	})
}
