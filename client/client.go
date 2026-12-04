package client

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"pbxgo/config"
	"pbxgo/database"
	"pbxgo/modules"
	"strings"
	"syscall"

	"github.com/amarnathcjd/gogram/telegram"
)

var Clients []*telegram.Client

// sessionFilePath returns the on-disk path gogram v1.7.3 uses for a SessionName.
// gogram appends ".session" to SessionName and creates the file in CWD.
func sessionFilePath(sessionName string) string {
	return sessionName + ".session"
}

// isStaleSessionError returns true for any error caused by an invalid or
// expired session file. All of these are recoverable by deleting the session
// file and reconnecting from scratch.
func isStaleSessionError(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	// MTProto handshake failures (corrupt/partial auth key)
	if strings.Contains(msg, "new_nonce_hash") ||
		strings.Contains(msg, "handshake") ||
		strings.Contains(msg, "nonce mismatch") ||
		strings.Contains(msg, "dh:") ||
		strings.Contains(msg, "wrong nonce") {
		return true
	}
	// Telegram RPC errors indicating a genuinely stale/invalidated session
	if strings.Contains(msg, "auth_key_duplicated") ||
		strings.Contains(msg, "session_revoked") ||
		strings.Contains(msg, "session_expired") {
		return true
	}
	return false
}

// isHandshakeError is kept as an alias for backward compatibility.
func isHandshakeError(err error) bool { return isStaleSessionError(err) }

// deleteSessionFile removes a session file, logging at debug level only.
// A missing file is not an error.
func deleteSessionFile(sessionName string) {
	path := sessionFilePath(sessionName)
	if err := os.Remove(path); err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			slog.Debug("Session file removal skipped",
				"path", path, "reason", err.Error())
		}
	} else {
		slog.Info("Stale session file removed", "path", path)
	}
}

// connectBot connects and authorizes a single bot.
// Handles stale sessions (delete + retry) and distinguishes them from
// credential errors (bad AppID/AppHash) so the error message is actionable.
// The token is never written to any log.
func connectBot(i int, token string, cfg telegram.ClientConfig) (*telegram.Client, error) {
	sessionName := cfg.SessionName

	attempt := func() (*telegram.Client, error) {
		cl, err := telegram.NewClient(cfg)
		if err != nil {
			return nil, fmt.Errorf("client creation: %w", err)
		}
		if _, err = cl.Conn(); err != nil {
			return nil, fmt.Errorf("connecting to telegram servers: %w", err)
		}

		authorized, err := cl.IsAuthorized()
		if err != nil {
			errLow := strings.ToLower(err.Error())
			// gogram v1.7.3: fresh auth key (bot not logged in yet) returns
			// AUTH_KEY_UNREGISTERED from UpdatesGetState. This is NOT a stale
			// session — the auth key is valid, we just haven't called LoginBot yet.
			// Treat as "not authorized" and fall through to LoginBot.
			if strings.Contains(errLow, "auth_key_unregistered") ||
				strings.Contains(errLow, "auth_key_invalid") {
				authorized = false
			} else {
				return nil, fmt.Errorf("authorization check: %w", err)
			}
		}

		if !authorized {
			if err = cl.LoginBot(token); err != nil {
				return nil, fmt.Errorf("bot login: %w", err)
			}
		} else {
			slog.Info("Existing session restored", "bot", i+1)
		}
		return cl, nil
	}

	cl, err := attempt()
	if err == nil {
		return cl, nil
	}

	if !isStaleSessionError(err) {
		return nil, err
	}

	// Stale existing session (handshake hash mismatch etc) — delete and retry once.
	slog.Warn("Stale session detected — clearing and retrying",
		"bot", i+1, "detail", err.Error())
	deleteSessionFile(sessionName)

	cl, retryErr := attempt()
	if retryErr != nil {
		return nil, fmt.Errorf(
			"connect failed after session reset (first: %v; retry: %w)",
			err, retryErr,
		)
	}
	return cl, nil
}

// InitMultiBots starts all configured bots.
// Returns a non-nil error if zero bots connected — the caller must treat this as fatal.
func InitMultiBots() error {
	tokens := config.GetBotTokens()
	if len(tokens) == 0 {
		return fmt.Errorf("no BOT_TOKEN found in environment")
	}

	for i, token := range tokens {
		// Store sessions in a dedicated subdirectory.
		// This keeps the working directory clean and makes cleanup unambiguous.
		// gogram v1.7.3 cache path = "cache" + SessionName + "_dcID.db"
		// So SessionName "sessions/bot_1" → cache at "cachesessions/bot_1_*.db"
		// Avoid this by using a flat name and creating both dirs explicitly.
		sessionName := fmt.Sprintf("bot_%d", i+1)
		_ = os.MkdirAll("sessions", 0o700) // for *.session files (unused with flat name)
		_ = os.MkdirAll("cache", 0o700)    // for gogram cache files: cache/bot_N_*.db

		cfg := telegram.ClientConfig{
			AppID:    config.AppConfig.AppID,
			AppHash:  config.AppConfig.AppHash,
			LogLevel: telegram.LogInfo,
			// SessionName is the base path; gogram appends ".session".
			SessionName: sessionName,
			DeviceConfig: telegram.DeviceConfig{
				DeviceModel: fmt.Sprintf("PbxGo-Bot%d", i+1),
				// Use an Android system version string; "Go 1.26" triggers
				// stricter checks on some Telegram DCs.
				SystemVersion:  "Android 13",
				AppVersion:     "v2.1.0",
				LangCode:       "en",
				SystemLangCode: "en-US",
			},
		}

		cl, err := connectBot(i, token, cfg)
		if err != nil {
			// Log the error without the token, app hash or any credential.
			slog.Error("Bot connect failed", "bot", i+1, "error", err.Error())
			continue
		}

		Clients = append(Clients, cl)

		if me := cl.Me(); me != nil {
			slog.Info("Bot started", "bot", i+1, "id", me.ID, "username", me.Username)
		} else {
			slog.Info("Bot started", "bot", i+1)
		}

		go modules.ResumeRaids(cl)
		go modules.ResumeCustomWatchers()
	}

	// Load persisted speed from MongoDB
	modules.InitSpeed()

	if len(Clients) == 0 {
		return fmt.Errorf(
			"all %d bot(s) failed to connect; "+
				"if the error is a handshake failure, verify AppID/AppHash and "+
				"delete any leftover *.session files, then retry",
			len(tokens),
		)
	}

	if len(Clients) < len(tokens) {
		slog.Warn("Partial startup — some bots failed",
			"connected", len(Clients), "total", len(tokens))
	}

	return nil
}

// RegisterHandlers registers module handlers on every connected bot client.
func RegisterHandlers() {
	for _, cl := range Clients {
		modules.Load(cl)
	}
	slog.Info("Handlers registered", "bots", len(Clients))
}

// Run blocks until SIGINT/SIGTERM.
// Returns an error immediately if no bots are running.
func Run() error {
	if len(Clients) == 0 {
		return fmt.Errorf("no connected bots — nothing to run")
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	for _, cl := range Clients {
		go cl.Idle()
	}

	<-quit
	slog.Info("Shutting down PbxGo...")
	database.Disconnect()
	return nil
}
