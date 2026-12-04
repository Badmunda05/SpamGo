package modules

import (
	"strings"
	"sync"
	"time"

	"pbxgo/config"

	"github.com/amarnathcjd/gogram/telegram"
)

/*
	PbxGo Gali Spam Module
	Ported from PBX_SPAM_USERBOT galispam.py
	.galispam     — starts continuous gali loop (each line is a separate message)
	.stopgalispam — stops the loop
*/

// ─────────────────────────────────────────────
// Active galispam tracker — per chat
// ─────────────────────────────────────────────

var (
	activeGaliChats   = make(map[int64]bool)
	activeGaliChatsMu sync.Mutex
)

func setGaliActive(chatID int64) {
	activeGaliChatsMu.Lock()
	activeGaliChats[chatID] = true
	activeGaliChatsMu.Unlock()
}

func setGaliStopped(chatID int64) {
	activeGaliChatsMu.Lock()
	delete(activeGaliChats, chatID)
	activeGaliChatsMu.Unlock()
}

func isGaliActive(chatID int64) bool {
	activeGaliChatsMu.Lock()
	defer activeGaliChatsMu.Unlock()
	return activeGaliChats[chatID]
}

// ─────────────────────────────────────────────
// .galispam — continuous gali loop
// Sends each line of GALISPAM_LINES as a separate message,
// loops until .stopgalispam is called.
// ─────────────────────────────────────────────

func galispamHandler(m *telegram.NewMessage) error {
	chatID := m.ChatID()

	if isGaliActive(chatID) {
		Reply(m, "⚠️ <b>ɢᴀʟɪsᴘᴀᴍ ᴀʟʀᴇᴀᴅʏ ʀᴜɴɴɪɴɢ!</b> ᴜsᴇ <code>.stopgalispam</code> ꜰɪʀsᴛ.")
		return nil
	}

	// MUST fetch reply target BEFORE Delete — reply context lost after
	target, replyToID := GetReplyTarget(m)

	_, _ = m.Delete()
	setGaliActive(chatID)

	go func() {
		for isGaliActive(chatID) {
			for _, line := range config.GALISPAM_LINES {
				if !isGaliActive(chatID) {
					return
				}
				msg := WithMention(target, line)
				opts := &telegram.SendOptions{ParseMode: telegram.HTML}
				if replyToID > 0 {
					opts.ReplyID = replyToID
				}
				_, err := m.Client.SendMessage(chatID, msg, opts)
				if err != nil {
					errText := strings.ToUpper(err.Error())
					if strings.Contains(errText, "FLOOD_WAIT") {
						wait := extractFloodWait(errText)
						if wait <= 0 {
							wait = 5
						}
						time.Sleep(time.Duration(wait+1) * time.Second)
						continue
					}
					time.Sleep(2 * time.Second)
					continue
				}
				time.Sleep(GetDelay(300 * time.Millisecond))
			}
		}
	}()

	return nil
}

// ─────────────────────────────────────────────
// .stopgalispam — stops the gali loop
// ─────────────────────────────────────────────

func stopGalispamHandler(m *telegram.NewMessage) error {
	chatID := m.ChatID()

	if !isGaliActive(chatID) {
		_, _ = m.Delete()
		Reply(m, "ℹ️ ɴᴏ ɢᴀʟɪsᴘᴀᴍ ʀᴜɴɴɪɴɢ ʜᴇʀᴇ.")
		return nil
	}

	setGaliStopped(chatID)
	_, _ = m.Delete()
	Reply(m, "🛑 <b>ɢᴀʟɪsᴘᴀᴍ sᴛᴏᴘᴘᴇᴅ!</b>")
	return nil
}

// ─────────────────────────────────────────────
// REGISTER
// ─────────────────────────────────────────────

func init() {
	Register(ModuleInfo{
		Name:        "GaliSpam",
		Description: "Continuous gali message loop",
		Commands: []CommandInfo{
			{Pattern: "galispam",     Handler: galispamHandler,     Sudo: true},
			{Pattern: "stopgalispam", Handler: stopGalispamHandler, Sudo: true},
		},
	})
}
