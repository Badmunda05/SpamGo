package modules

import (
	"math/rand"
	"time"

	"pbxgo/config"

	"github.com/amarnathcjd/gogram/telegram"
)

/*
	Roast + Flirt Module
	.roast  [n] — mixed roast (all languages)
	.proast [n] — Punjabi roast only
	.hroast [n] — Hindi roast only
	.eroast [n] — English roast only

	.flirt  [n] [chatID] — Punjabi flirt
	.hflirt [n] [chatID] — Hinglish flirt
	.eflirt [n] [chatID] — English flirt

	All support reply → mention target in every message.
*/

func roastLoop(m *telegram.NewMessage, pool []string) error {
	count, chatID := parseRemoteArgs(m)
	if count < 1 {
		count = 1
	}
	if count > 50 {
		count = 50
	}

	target, replyToID := GetReplyTarget(m)
	_, _ = m.Delete()

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	for i := 0; i < count; i++ {
		text := pool[rng.Intn(len(pool))]
		msg := WithMention(target, text)

		opts := &telegram.SendOptions{ParseMode: telegram.HTML}
		if replyToID > 0 {
			opts.ReplyID = replyToID
		}
		_, err := m.Client.SendMessage(chatID, msg, opts)
		if err != nil {
			if handleFlood(err) {
				i--
				continue
			}
			if chatID != m.ChatID() {
				Reply(m, "❌ ʙᴏᴛ ɴᴏᴛ ɪɴ ᴛʜᴀᴛ ɢʀᴏᴜᴘ.")
				return nil
			}
			time.Sleep(2 * time.Second)
		}
		time.Sleep(GetDelay(600 * time.Millisecond))
	}
	return nil
}

func roastHandler(m *telegram.NewMessage) error  { return roastLoop(m, config.ROAST) }
func proastHandler(m *telegram.NewMessage) error { return roastLoop(m, config.ROAST_PBI) }
func hroastHandler(m *telegram.NewMessage) error { return roastLoop(m, config.ROAST_HI) }
func eroastHandler(m *telegram.NewMessage) error { return roastLoop(m, config.ROAST_EN) }

// ─────────────────────────────────────────────
// Flirt
// ─────────────────────────────────────────────

func flirtLoop(m *telegram.NewMessage, pool []string) error {
	count, chatID := parseRemoteArgs(m)
	if count < 1 {
		count = 1
	}
	if count > 50 {
		count = 50
	}

	target, replyToID := GetReplyTarget(m)
	_, _ = m.Delete()

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	for i := 0; i < count; i++ {
		text := pool[rng.Intn(len(pool))]
		msg := WithMention(target, text)

		opts := &telegram.SendOptions{ParseMode: telegram.HTML}
		if replyToID > 0 {
			opts.ReplyID = replyToID
		}
		_, err := m.Client.SendMessage(chatID, msg, opts)
		if err != nil {
			if handleFlood(err) {
				i--
				continue
			}
			if chatID != m.ChatID() {
				Reply(m, "❌ ʙᴏᴛ ɴᴏᴛ ɪɴ ᴛʜᴀᴛ ɢʀᴏᴜᴘ.")
				return nil
			}
			time.Sleep(2 * time.Second)
		}
		time.Sleep(GetDelay(600 * time.Millisecond))
	}
	return nil
}

func flirtHandler(m *telegram.NewMessage) error  { return flirtLoop(m, config.FLIRT) }
func hflirtHandler(m *telegram.NewMessage) error { return flirtLoop(m, config.HFLIRT) }
func eflirtHandler(m *telegram.NewMessage) error { return flirtLoop(m, config.EFLIRT) }

// ─────────────────────────────────────────────
// REGISTER
// ─────────────────────────────────────────────

func init() {
	Register(ModuleInfo{
		Name:        "RoastFlirt",
		Description: "Language-specific roast + flirt with mention/remote support",
		Commands: []CommandInfo{
			{Pattern: "roast",  Handler: roastHandler,  Sudo: true},
			{Pattern: "proast", Handler: proastHandler, Sudo: true},
			{Pattern: "hroast", Handler: hroastHandler, Sudo: true},
			{Pattern: "eroast", Handler: eroastHandler, Sudo: true},
			{Pattern: "flirt",  Handler: flirtHandler,  Sudo: true},
			{Pattern: "hflirt", Handler: hflirtHandler, Sudo: true},
			{Pattern: "eflirt", Handler: eflirtHandler, Sudo: true},
		},
	})
}
