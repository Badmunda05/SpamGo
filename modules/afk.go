package modules

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/amarnathcjd/gogram/telegram"
)

/*
	PbxGo AFK Module
	Ported from PBX_SPAM_USERBOT afk.py
	.afk [reason] — set AFK with optional reason
	.unafk        — clear AFK manually
	Auto-triggered: clears when owner sends a message
	Auto-reply: notifies anyone who mentions/replies while AFK
*/

// ─────────────────────────────────────────────
// AFK State
// ─────────────────────────────────────────────

type afkState struct {
	active    bool
	reason    string
	since     time.Time
	notified  map[int64]bool // userID → already notified this session
}

var (
	afkMu      sync.Mutex
	currentAFK = &afkState{notified: make(map[int64]bool)}
)

func setAFK(reason string) {
	afkMu.Lock()
	defer afkMu.Unlock()
	currentAFK.active = true
	currentAFK.reason = reason
	currentAFK.since = time.Now()
	currentAFK.notified = make(map[int64]bool)
}

func clearAFK() {
	afkMu.Lock()
	defer afkMu.Unlock()
	currentAFK.active = false
	currentAFK.reason = ""
	currentAFK.notified = make(map[int64]bool)
}

func isAFK() (bool, string, time.Time) {
	afkMu.Lock()
	defer afkMu.Unlock()
	return currentAFK.active, currentAFK.reason, currentAFK.since
}

func alreadyNotified(userID int64) bool {
	afkMu.Lock()
	defer afkMu.Unlock()
	return currentAFK.notified[userID]
}

func markNotified(userID int64) {
	afkMu.Lock()
	defer afkMu.Unlock()
	currentAFK.notified[userID] = true
}

// ─────────────────────────────────────────────
// .afk [reason] — activate AFK
// ─────────────────────────────────────────────

func afkHandler(m *telegram.NewMessage) error {
	ok, _, _ := isAFK()
	if ok {
		Reply(m, "🙄 <b>ʏᴏᴜ ᴀʀᴇ ᴀʟʀᴇᴀᴅʏ ᴀꜰᴋ!</b> ᴜsᴇ <code>.unafk</code> ꜰɪʀsᴛ.")
		return nil
	}

	reason := GetArgs(m)
	if reason == "" {
		reason = "Not specified"
	}

	_, _ = m.Delete()
	setAFK(reason)
	Reply(m, fmt.Sprintf(
		"🫡 <b>ɢᴏɪɴɢ ᴀꜰᴋ!</b>\n» <b>ʀᴇᴀsᴏɴ:</b> <code>%s</code>",
		htmlEscape(reason),
	))
	return nil
}

// ─────────────────────────────────────────────
// .unafk — manually clear AFK
// ─────────────────────────────────────────────

func unafkHandler(m *telegram.NewMessage) error {
	ok, _, since := isAFK()
	if !ok {
		Reply(m, "ℹ️ ʏᴏᴜ ᴀʀᴇ ɴᴏᴛ ᴀꜰᴋ.")
		return nil
	}

	dur := time.Since(since)
	clearAFK()
	_, _ = m.Delete()
	Reply(m, fmt.Sprintf(
		"✅ <b>ᴡᴇʟᴄᴏᴍᴇ ʙᴀᴄᴋ!</b>\n» <b>ᴀᴡᴀʏ ꜰᴏʀ:</b> <code>%s</code>",
		formatDuration(dur),
	))
	return nil
}

// ─────────────────────────────────────────────
// TriggerAFKWatcher — called by module.go on every incoming message
// Handles:
//   1. Owner sent a message → auto-clear AFK
//   2. Someone mentions/replies to owner while AFK → notify them once
// ─────────────────────────────────────────────

func TriggerAFKWatcher(m *telegram.NewMessage, ownerID int64) {
	ok, reason, since := isAFK()
	if !ok {
		return
	}

	senderID := m.SenderID()

	// Owner sent a message → auto-clear
	if senderID == ownerID {
		dur := time.Since(since)
		clearAFK()
		_, _ = m.Client.SendMessage(m.ChatID(),
			fmt.Sprintf("✅ <b>ᴡᴇʟᴄᴏᴍᴇ ʙᴀᴄᴋ!</b>\n» <b>ᴀᴡᴀʏ ꜰᴏʀ:</b> <code>%s</code>", formatDuration(dur)),
			&telegram.SendOptions{ParseMode: telegram.HTML},
		)
		return
	}

	// Someone mentioning/replying to owner while we're AFK
	isMentioned := false
	text := m.Text()

	// Check reply
	if m.IsReply() {
		replyMsg, err := m.GetReplyMessage()
		if err == nil && replyMsg != nil && replyMsg.SenderID() == ownerID {
			isMentioned = true
		}
	}

	// Check text mention
	if !isMentioned && strings.Contains(text, fmt.Sprintf("%d", ownerID)) {
		isMentioned = true
	}

	if !isMentioned {
		return
	}

	// Don't spam-notify same user
	if alreadyNotified(senderID) {
		return
	}
	markNotified(senderID)

	reasonText := "Not specified"
	if reason != "" {
		reasonText = reason
	}
	dur := time.Since(since)

	notifyText := fmt.Sprintf(
		"😴 <b>ɪ ᴀᴍ ᴀꜰᴋ ʀɪɢʜᴛ ɴᴏᴡ!</b>\n» <b>ʀᴇᴀsᴏɴ:</b> <code>%s</code>\n» <b>ꜱɪɴᴄᴇ:</b> <code>%s</code>",
		htmlEscape(reasonText),
		formatDuration(dur),
	)
	_, _ = m.Client.SendMessage(m.ChatID(), notifyText, &telegram.SendOptions{
		ParseMode: telegram.HTML,
		ReplyID:   int32(m.ID),
	})
}

func formatDuration(d time.Duration) string {
	d = d.Round(time.Second)
	h := int(d.Hours())
	m := int(d.Minutes()) % 60
	s := int(d.Seconds()) % 60
	if h > 0 {
		return fmt.Sprintf("%dh %dm %ds", h, m, s)
	}
	if m > 0 {
		return fmt.Sprintf("%dm %ds", m, s)
	}
	return fmt.Sprintf("%ds", s)
}

// ─────────────────────────────────────────────
// REGISTER
// ─────────────────────────────────────────────

func init() {
	Register(ModuleInfo{
		Name:        "AFK",
		Description: "Away from keyboard mode",
		Commands: []CommandInfo{
			{Pattern: "afk",   Handler: afkHandler,   Sudo: false},
			{Pattern: "unafk", Handler: unafkHandler, Sudo: false},
		},
	})
}
