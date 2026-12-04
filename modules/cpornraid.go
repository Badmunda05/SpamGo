package modules

import (
	"fmt"
	"math/rand"
	"strings"
	"sync"
	"time"

	"pbxgo/config"
	"pbxgo/database"

	"github.com/amarnathcjd/gogram/telegram"
)

/*
	Combo Porn Raid Module
	Language-specific porn+text combos + reply watchers
	Punjabi: pporn/ppraid/pprraid
	Hindi:   hporn/hpraid/hprraid
	English: eporn/epraid/eprraid

	Bug fix from original praid: if SendMedia with caption fails (some backends
	silently drop caption on certain video URLs), fallback sends text separately.
*/

// ─────────────────────────────────────────────
// Combo Reply Watcher — per chat
// ─────────────────────────────────────────────

type comboReplySession struct {
	targetUID int64
	textPool  []string
	lang      string
}

var (
	comboWatchers   = make(map[int64]comboReplySession)
	comboWatchersMu sync.Mutex
)

func comboLangToType(lang string) string {
	switch lang {
	case "HINDI":
		return "hprraid"
	case "ENGLISH":
		return "eprraid"
	case "CUSTOM_PORN":
		return "cpreplyraid"
	default:
		return "pprraid"
	}
}

func setComboWatcher(chatID int64, uid int64, pool []string, lang string) {
	comboWatchersMu.Lock()
	comboWatchers[chatID] = comboReplySession{targetUID: uid, textPool: pool, lang: lang}
	comboWatchersMu.Unlock()
	go database.SaveWatcher(chatID, uid, comboLangToType(lang), nil)
}

func clearComboWatcher(chatID int64) {
	comboWatchersMu.Lock()
	if s, ok := comboWatchers[chatID]; ok {
		go database.DeleteWatcher(chatID, comboLangToType(s.lang))
	}
	delete(comboWatchers, chatID)
	comboWatchersMu.Unlock()
}

// TriggerComboReplyRaid fires when any message arrives — called from module.go
func TriggerComboReplyRaid(m *telegram.NewMessage) {
	chatID := m.ChatID()
	senderID := m.SenderID()

	comboWatchersMu.Lock()
	session, active := comboWatchers[chatID]
	comboWatchersMu.Unlock()

	if !active || senderID != session.targetUID {
		return
	}
	// Keep watcher ACTIVE — fires on every target message until .stopreplyraid

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	baseText := session.textPool[rng.Intn(len(session.textPool))]
	videoURL := config.PORNVIDEOS[rng.Intn(len(config.PORNVIDEOS))]

	// Mention the target in combo reply raid response
	name := fmt.Sprintf("%d", senderID)
	if m.Sender != nil && m.Sender.FirstName != "" {
		name = m.Sender.FirstName
	}
	text := fmt.Sprintf(`<a href="tg://user?id=%d">%s</a> %s`, senderID, htmlEscape(name), baseText)

	sendComboMedia(m.Client, chatID, videoURL, text, int32(m.ID))
}

// sendComboMedia — video + caption with fallback
func sendComboMedia(client *telegram.Client, chatID int64, videoURL, text string, replyID int32) {
	opts := &telegram.MediaOptions{
		Caption:   text,
		ParseMode: telegram.HTML,
	}
	if replyID > 0 {
		opts.ReplyID = replyID
	}

	_, err := client.SendMedia(chatID, videoURL, opts)
	if err != nil {
		errUp := strings.ToUpper(err.Error())
		if strings.Contains(errUp, "FLOOD_WAIT") {
			wait := extractFloodWait(errUp)
			if wait <= 0 {
				wait = 5
			}
			time.Sleep(time.Duration(wait+1) * time.Second)
			_, err = client.SendMedia(chatID, videoURL, opts)
		}
		// Fallback: send text separately if media+caption still fails
		if err != nil {
			_, _ = client.SendMedia(chatID, videoURL, &telegram.MediaOptions{ReplyID: replyID})
			time.Sleep(500 * time.Millisecond)
			sendOpts := &telegram.SendOptions{ParseMode: telegram.HTML}
			if replyID > 0 {
				sendOpts.ReplyID = replyID
			}
			_, _ = client.SendMessage(chatID, text, sendOpts)
		}
	}
}

// ─────────────────────────────────────────────
// Generic combo porn loop
// ─────────────────────────────────────────────

func comboPornLoop(m *telegram.NewMessage, textPool []string, count int) error {
	var replyToID int32
	if m.IsReply() {
		if r, err := m.GetReplyMessage(); err == nil && r != nil {
			replyToID = int32(r.ID)
		}
	}
	_, _ = m.Delete()
	setRaidActive(m.ChatID())
	defer setRaidStopped(m.ChatID())

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))

	for i := 0; i < count; i++ {
		if !isRaidActive(m.ChatID()) {
			break
		}
		text := textPool[rng.Intn(len(textPool))]
		video := config.PORNVIDEOS[rng.Intn(len(config.PORNVIDEOS))]
		sendComboMedia(m.Client, m.ChatID(), video, text, replyToID)
		time.Sleep(1200 * time.Millisecond)
	}
	return nil
}

// ─────────────────────────────────────────────
// Generic combo reply watcher setter
// ─────────────────────────────────────────────

func comboPornReplyRaidStart(m *telegram.NewMessage, textPool []string, lang string) error {
	if !m.IsReply() {
		Reply(m, "↩️ ʀᴇᴘʟʏ ᴛᴏ ᴛᴀʀɢᴇᴛ's ᴍᴇssᴀɢᴇ ꜰɪʀsᴛ.")
		return nil
	}
	r, err := m.GetReplyMessage()
	if err != nil || r == nil {
		Reply(m, "❌ ꜰᴀɪʟᴇᴅ ᴛᴏ ɢᴇᴛ ʀᴇᴘʟɪᴇᴅ ᴍᴇssᴀɢᴇ.")
		return nil
	}
	uid := r.SenderID()
	chatID := m.ChatID()
	setComboWatcher(chatID, uid, textPool, lang)
	_, _ = m.Delete()
	_, _ = m.Client.SendMessage(chatID, fmt.Sprintf(
		"👁 <b>ᴄᴏᴍʙᴏ ʀᴇᴘʟʏ ʀᴀɪᴅ [%s] ᴀᴄᴛɪᴠᴇ</b>\n» ᴛᴀʀɢᴇᴛ: <code>%d</code>", lang, uid,
	), &telegram.SendOptions{ParseMode: telegram.HTML})
	return nil
}

// ─────────────────────────────────────────────
// PUNJABI (pporn/ppraid/pprraid)
// pporn  = Punjabi PUNRAID text + porn video
// ppraid = same (alias)
// pprraid = reply watcher
// ─────────────────────────────────────────────

// pporn / ppraid moved to praid.go with mention support

func ppraidHandler(m *telegram.NewMessage) error {
	// alias: ppraid = pporn in praid.go
	return ppornHandler(m)
}

func pprraidHandler(m *telegram.NewMessage) error {
	return comboPornReplyRaidStart(m, config.PUNRAID, "PUNJABI")
}

// ─────────────────────────────────────────────
// HINDI (hporn/hpraid/hprraid)
// hporn = RAID (hindi gali) text + porn
// ─────────────────────────────────────────────

func hpornHandler(m *telegram.NewMessage) error {
	var count int
	fmt.Sscanf(GetArgs(m), "%d", &count)
	if count < 1 {
		Reply(m, "⚠️ <b>ᴜsᴀɢᴇ:</b> <code>.hporn 10</code>")
		return nil
	}
	return comboPornLoop(m, config.RAID, count)
}

func hpraidHandler(m *telegram.NewMessage) error { return hpornHandler(m) }

func hprraidHandler(m *telegram.NewMessage) error {
	return comboPornReplyRaidStart(m, config.RAID, "HINDI")
}

// ─────────────────────────────────────────────
// ENGLISH (eporn/epraid/eprraid)
// eporn = PORNTEXT (existing) + porn video
// ─────────────────────────────────────────────

func epornHandler(m *telegram.NewMessage) error {
	var count int
	fmt.Sscanf(GetArgs(m), "%d", &count)
	if count < 1 {
		Reply(m, "⚠️ <b>ᴜsᴀɢᴇ:</b> <code>.eporn 10</code>")
		return nil
	}
	return comboPornLoop(m, config.PORNTEXT, count)
}

func epraidHandler(m *telegram.NewMessage) error { return epornHandler(m) }

func eprraidHandler(m *telegram.NewMessage) error {
	return comboPornReplyRaidStart(m, config.PORNTEXT, "ENGLISH")
}

// ─────────────────────────────────────────────
// REGISTER
// ─────────────────────────────────────────────

func init() {
	Register(ModuleInfo{
		Name:        "ComboPornRaid",
		Description: "Porn + Language Text combo raids (Punjab/Hindi/English)",
		Commands: []CommandInfo{
			{Pattern: "ppraid",   Handler: ppraidHandler,   Sudo: true},
			{Pattern: "pprraid",  Handler: pprraidHandler,  Sudo: true},
			{Pattern: "hporn",    Handler: hpornHandler,    Sudo: true},
			{Pattern: "hpraid",   Handler: hpraidHandler,   Sudo: true},
			{Pattern: "hprraid",  Handler: hprraidHandler,  Sudo: true},
			{Pattern: "eporn",    Handler: epornHandler,    Sudo: true},
			{Pattern: "epraid",   Handler: epraidHandler,   Sudo: true},
			{Pattern: "eprraid",  Handler: eprraidHandler,  Sudo: true},
		},
	})
}
