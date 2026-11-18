package tmaauth

import (
	"context"
	"errors"
	"net/url"
	"testing"
	"time"

	initdata "github.com/telegram-mini-apps/init-data-golang"
)

func TestTmaAuth_ParseToken(t *testing.T) {
	ctx := context.Background()
	secretToken := "test"
	claims := Claims{
		ChatInstance:    123,
		CanSendAfterRaw: 1234,
		User: initdata.User{
			AddedToAttachmentMenu: false,
			AllowsWriteToPm:       false,
			FirstName:             "full_name",
			ID:                    1,
			IsBot:                 false,
			IsPremium:             false,
			LastName:              "last_name",
			Username:              "username",
			LanguageCode:          "",
			PhotoURL:              "",
		},
		AuthDateRaw: int(time.Now().Unix()),
	}
	tmaAuth := NewTmaAuth(secretToken, time.Hour)
	token, err := tmaAuth.GenerateToken(ctx, &claims)
	if err != nil {
		t.Error(err)
	}
	t.Log(token)
	parsedClaims, err := tmaAuth.ParseToken(ctx, token)
	if err != nil {
		t.Error(err)
		return
	}
	if parsedClaims.User.ID != claims.User.ID {
		t.Errorf("expected %d, got %d", claims.User.ID, parsedClaims.User.ID)
	}
}

func TestTmaAuth_EmptyTokenRejected(t *testing.T) {
	ctx := context.Background()
	for _, auth := range []*TmaAuth{
		NewTmaAuth("", time.Hour),
		NewTmaAuth("   ", time.Hour),
		NewTmaAuth("\t\n ", time.Hour),
		{},
		nil,
	} {
		if _, err := auth.ParseToken(ctx, "user=%7B%22id%22%3A1%7D&hash=x"); !errors.Is(err, ErrEmptyBotToken) {
			t.Errorf("ParseToken error = %v, want ErrEmptyBotToken", err)
		}
		if _, err := auth.GenerateToken(ctx, &Claims{}); !errors.Is(err, ErrEmptyBotToken) {
			t.Errorf("GenerateToken error = %v, want ErrEmptyBotToken", err)
		}
	}
}

func TestTmaAuth_GenerateTokenStringFields(t *testing.T) {
	ctx := context.Background()
	auth := NewTmaAuth("123456:test-token", time.Hour)
	token, err := auth.GenerateToken(ctx, &Claims{
		QueryID:     "AAHdF6IQAAAAAN0XohDhrOrc",
		ChatType:    initdata.ChatTypePrivate,
		User:        initdata.User{ID: 42, Username: "alice"},
		AuthDateRaw: int(time.Now().Unix()),
	})
	if err != nil {
		t.Fatalf("GenerateToken: %v", err)
	}
	parsed, err := auth.ParseToken(ctx, token)
	if err != nil {
		t.Fatalf("ParseToken: %v", err)
	}
	if parsed.QueryID != "AAHdF6IQAAAAAN0XohDhrOrc" {
		t.Errorf("QueryID = %q, want AAHdF6IQAAAAAN0XohDhrOrc", parsed.QueryID)
	}
	if parsed.ChatType != initdata.ChatTypePrivate {
		t.Errorf("ChatType = %q, want %q", parsed.ChatType, initdata.ChatTypePrivate)
	}
}

func TestTmaAuth_GenerateTokenOmitsZeroOptionalFields(t *testing.T) {
	ctx := context.Background()
	auth := NewTmaAuth("123456:test-token", time.Hour)
	token, err := auth.GenerateToken(ctx, &Claims{
		User:        initdata.User{ID: 42, Username: "alice"},
		AuthDateRaw: int(time.Now().Unix()),
	})
	if err != nil {
		t.Fatalf("GenerateToken: %v", err)
	}
	values, err := url.ParseQuery(token)
	if err != nil {
		t.Fatalf("ParseQuery(%q): %v", token, err)
	}
	for _, unexpected := range []string{"chat", "receiver", "can_send_after", "chat_instance", "chat_type", "query_id", "start_param"} {
		if values.Has(unexpected) {
			t.Errorf("unexpected zero-value query param %q=%q in token %q", unexpected, values.Get(unexpected), token)
		}
	}
	if !values.Has("user") || !values.Has("hash") || !values.Has("auth_date") {
		t.Fatalf("expected user, hash, auth_date in %q", token)
	}
	parsed, err := auth.ParseToken(ctx, token)
	if err != nil {
		t.Fatalf("ParseToken: %v", err)
	}
	if parsed.User.ID != 42 || parsed.User.Username != "alice" {
		t.Errorf("parsed User = %+v, want ID=42 Username=alice", parsed.User)
	}
}
