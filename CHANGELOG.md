# Changelog

This file starts after v0.0.3. Earlier releases had no changelog.

## Unreleased

### Changed

- **BREAKING (`telegram`)**: `Bot.Close` is removed. It called the Bot API
  `close` method, which only prepares a bot for a move to another Bot API server
  and fails with 429 for the first 10 minutes after launch, and it detached the
  client that running handlers still use. Delete the call from your shutdown code:
  cancelling the context of `Start` stops the bot.

  | Before | After |
  |---|---|
  | `app.Close(ctx)` on shutdown | nothing |
  | `app.Close(ctx)` to move to another Bot API server | `app.API().Close(ctx)` |

- **Behavior change (`telegram`)**: callback data is encoded with
  `jsoncompressor` v0.1.0, which writes types with a text form (`uuid.UUID`,
  `net.IP`, `netip.Addr`) as strings. Buttons sent before the upgrade whose
  payload has such a field no longer decode.

## v0.0.4 (2026-11-19)

### Added

- Package documentation (`telegram/doc.go`, `tmaauth/doc.go`), exported API
  contract comments, and runnable examples (`telegram/example_test.go`,
  `tmaauth/example_test.go`).
- Expanded `README.md` with installation instructions, a `telegram` quickstart,
  `tmaauth` usage, and pkg.go.dev documentation links.

### Changed

- **Behavior change (`tmaauth`)**: `TmaAuth.ParseToken` and
  `TmaAuth.GenerateToken` now return `ErrEmptyBotToken` when the bot token is
  empty or whitespace-only (including a zero-value `TmaAuth`), instead of
  accepting signatures keyed by an empty token.
- `telegram`: `trimBotMentions` and `NewGroupMessageFilterMiddleware` now match
  `@username` mentions and `/cmd@username` suffixes case-insensitively, and skip
  mention/suffix matching when the bot username is empty so bare `"@"` or
  `"/cmd@"` never matches.
- `telegram`: `Bot.BindRoute` skips operations whose metadata is `nil` or has
  both `Command` and `CallbackQuery` empty, and panics at registration time
  when `route[operation]` is `nil` for an operation being bound.
- `telegram`: `WithDefaultHandler(nil)` and `WithAuthExtractor(nil)` now ignore
  `nil` instead of clearing the default or previously configured handler or
  extractor.
- `telegram`: `SendMessage` now returns an error when the `*bot.Bot` client is
  `nil` (for example after `Bot.Close`), instead of panicking.
- `telegram`: Clarified `Bot.Close` documentation to note that it calls the
  Telegram Bot API `close` method and detaches the client, rather than stopping
  polling (cancel the `Start` context for that).

### Fixed

- `telegram`: `matchCommandMessage` treats `\r` as a command delimiter
  (handling `\r\n` line endings) and rejects bare `/command@` tokens with an
  empty bot username.
- `telegram`: `NewGroupMessageFilterMiddleware` returns `ctx.Err()` immediately
  when the request context is already cancelled and runs the shared
  `singleflight` `GetMe` request with `context.WithoutCancel` and a 10s timeout
  so one caller cancelling does not fail concurrent group messages.
- `telegram`: `SendMessage` and `SendErrorMessage` check for `nil` `*bot.Bot`
  before boxing it into the internal `apiClient` interface, preventing typed-nil
  panics.
- `telegram`: `RetryOnTooManyRequestsErrorContext` checks `ctx.Err()` before
  waiting to retry and skips `time.NewTimer(0)` when `RetryAfter <= 0`.
- `telegram`: Fixed `nilaway` check in `ExampleNewButton`
  (`telegram/example_test.go`).
- `tmaauth`: Reused the bound `str` variable instead of repeating the type
  assertion in `GenerateToken`.
