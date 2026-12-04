package modules

import (
	"fmt"
	"math/rand"
	"strings"
	"sync"
	"time"

	"pbxgo/config"

	"github.com/amarnathcjd/gogram/telegram"
)

// ─────────────────────────────────────────────
// Shayari active state tracker
// ─────────────────────────────────────────────

var (
	activeShayariChats   = make(map[int64]bool)
	activeShayariChatsMu sync.Mutex
)

func setShayariStopped(chatID int64) {
	activeShayariChatsMu.Lock()
	delete(activeShayariChats, chatID)
	activeShayariChatsMu.Unlock()
}

func isShayariActive(chatID int64) bool {
	activeShayariChatsMu.Lock()
	defer activeShayariChatsMu.Unlock()
	return activeShayariChats[chatID]
}

/*
	Shayari v2 — 4 language variants
	.shayari / .pshayari   — Punjabi romantic shayari
	.hshayari              — Hindi romantic shayari
	.eshayari              — English romantic shayari
	.ashayari              — All 3 pools mixed

	All support: [count] [chatID] remote targeting
	All support: reply → auto-reply to that message
*/

func shayariLoop(m *telegram.NewMessage, pool []string) error {
	count, chatID := parseRemoteArgs(m)
	if count < 1 {
		count = 1
	}
	if count > 30 {
		count = 30
	}

	var replyToID int32
	if m.IsReply() && chatID == m.ChatID() {
		if r, err := m.GetReplyMessage(); err == nil && r != nil {
			replyToID = int32(r.ID)
		}
	}
	_, _ = m.Delete()

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	for i := 0; i < count; i++ {
		text := pool[rng.Intn(len(pool))]
		opts := &telegram.SendOptions{ParseMode: telegram.MarkDown}
		if replyToID > 0 {
			opts.ReplyID = replyToID
		}
		_, err := m.Client.SendMessage(chatID, text, opts)
		if err != nil {
			if handleFlood(err) {
				i--
				continue
			}
			if chatID != m.ChatID() {
				Reply(m, fmt.Sprintf("❌ ʙᴏᴛ ɴᴏᴛ ɪɴ <code>%d</code>.", chatID))
				return nil
			}
			time.Sleep(2 * time.Second)
		}
		time.Sleep(700 * time.Millisecond)
	}
	return nil
}

func pshayariHandler(m *telegram.NewMessage) error {
	return shayariLoop(m, config.PBI_SHAYRI)
}

func hshayariHandler(m *telegram.NewMessage) error {
	return shayariLoop(m, config.HI_SHAYRI)
}

func eshayariHandler(m *telegram.NewMessage) error {
	return shayariLoop(m, config.ENG_SHAYRI)
}

// .ashayari — mixed pool from all 3 languages
func ashayariHandler(m *telegram.NewMessage) error {
	mixed := make([]string, 0, len(config.PBI_SHAYRI)+len(config.HI_SHAYRI)+len(config.ENG_SHAYRI))
	mixed = append(mixed, config.PBI_SHAYRI...)
	mixed = append(mixed, config.HI_SHAYRI...)
	mixed = append(mixed, config.ENG_SHAYRI...)
	return shayariLoop(m, mixed)
}

// .shayari — keep original SHAYARI list (backward compat)
func shayariHandler(m *telegram.NewMessage) error {
	return shayariLoop(m, config.SHAYARI)
}

// ─────────────────────────────────────────────
// Birthday v2 — 4 language variants
// .bday / .pbday  — Punjabi birthday
// .hbday          — Hindi birthday
// .ebday          — English birthday
// .abday          — All mixed
// ─────────────────────────────────────────────

func bdayLoop(m *telegram.NewMessage, pool []string, label string) error {
	args := strings.TrimSpace(GetArgs(m))
	parts := strings.Fields(args)

	var name, chatIDStr string
	switch len(parts) {
	case 0:
		name = ""
	case 1:
		name = parts[0]
	default:
		name = parts[0]
		chatIDStr = parts[len(parts)-1]
	}

	chatID := m.ChatID()
	var remoteChatID int64
	if chatIDStr != "" {
		fmt.Sscanf(chatIDStr, "%d", &remoteChatID)
		if remoteChatID != 0 {
			chatID = remoteChatID
		}
	}

	var replyToID int32
	if m.IsReply() && chatID == m.ChatID() {
		if r, err := m.GetReplyMessage(); err == nil && r != nil {
			replyToID = int32(r.ID)
		}
	}
	_, _ = m.Delete()

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	wish := pool[rng.Intn(len(pool))]

	var text string
	if name != "" {
		text = fmt.Sprintf("🎂 <b>%s</b>\n\n%s", htmlEscape(name), wish)
	} else {
		text = wish
	}

	opts := &telegram.SendOptions{ParseMode: telegram.HTML}
	if replyToID > 0 {
		opts.ReplyID = replyToID
	}
	_, err := m.Client.SendMessage(chatID, text, opts)
	if err != nil && chatID != m.ChatID() {
		Reply(m, fmt.Sprintf("❌ ʙᴏᴛ ɴᴏᴛ ɪɴ <code>%d</code>.", chatID))
	}
	return nil
}

func pbdayHandler(m *telegram.NewMessage) error  { return bdayLoop(m, config.BDAY, "Punjabi") }
func hbdayHandler(m *telegram.NewMessage) error  { return bdayLoop(m, config.HBDAY, "Hindi") }
func ebdayHandler(m *telegram.NewMessage) error  { return bdayLoop(m, config.EBDAY, "English") }

func abdayHandler(m *telegram.NewMessage) error {
	mixed := make([]string, 0, len(config.BDAY)+len(config.HBDAY)+len(config.EBDAY))
	mixed = append(mixed, config.BDAY...)
	mixed = append(mixed, config.HBDAY...)
	mixed = append(mixed, config.EBDAY...)
	return bdayLoop(m, mixed, "Mixed")
}

// .bday — original backward compat (Punjabi pool)
func bdayHandler(m *telegram.NewMessage) error { return pbdayHandler(m) }

// ─────────────────────────────────────────────
// REGISTER
// ─────────────────────────────────────────────

func init() {
	Register(ModuleInfo{
		Name:        "ShayariBday",
		Description: "Multilang shayari + birthday wishes",
		Commands: []CommandInfo{
			// Shayari
			{Pattern: "shayari",  Handler: shayariHandler,  Sudo: false},
			{Pattern: "pshayari", Handler: pshayariHandler, Sudo: false},
			{Pattern: "hshayari", Handler: hshayariHandler, Sudo: false},
			{Pattern: "eshayari", Handler: eshayariHandler, Sudo: false},
			{Pattern: "ashayari", Handler: ashayariHandler, Sudo: false},
			// Birthday
			{Pattern: "bday",  Handler: bdayHandler,  Sudo: false},
			{Pattern: "pbday", Handler: pbdayHandler, Sudo: false},
			{Pattern: "hbday", Handler: hbdayHandler, Sudo: false},
			{Pattern: "ebday", Handler: ebdayHandler, Sudo: false},
			{Pattern: "abday", Handler: abdayHandler, Sudo: false},
		},
	})
}
