package modules

import (
	"context"
	"fmt"
	"math/rand"
	"strings"
	"time"

	"pbxgo/database"

	"github.com/amarnathcjd/gogram/telegram"
)

/*
	Custom Raid Module — DB-backed per-chat lists
	4 list types: craid / cpraid / creplyraid / cpreplyraid

	.cadd  <text>   — add to craid list
	.cpadd <text>   — add to cpraid list
	.crradd <text>  — add to creplyraid list
	.cprradd <text> — add to cpreplyraid list

	.clist / .cplist / .crrlist / .cprrlist — show list
	.cremove <n> / .cpremove <n> / .crrremove <n> / .cprrremove <n> — remove by index

	.craid  <count>     — raid with custom list
	.cpraid <count>     — porn + custom text raid
	.creplyraid         — custom reply raid watcher
	.cpreplyraid        — custom porn + reply raid watcher
*/

// ─────────────────────────────────────────────
// DB helpers — stored as array in MongoDB
// collection: "custom_lists", doc: chatID + listType
// ─────────────────────────────────────────────

type CustomListType string

const (
	ListCRaid      CustomListType = "craid"
	ListCPRaid     CustomListType = "cpraid"
	ListCRRaid     CustomListType = "creplyraid"
	ListCPRRaid    CustomListType = "cpreplyraid"
)

func customListKey(chatID int64, lt CustomListType) string {
	return fmt.Sprintf("%d_%s", chatID, string(lt))
}

func getCustomList(chatID int64, lt CustomListType) []string {
	key := customListKey(chatID, lt)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	result := database.GetCustomList(ctx, key)
	return result
}

func addToCustomList(chatID int64, lt CustomListType, text string) int {
	key := customListKey(chatID, lt)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return database.AddCustomListItem(ctx, key, text)
}

func removeFromCustomList(chatID int64, lt CustomListType, idx int) bool {
	key := customListKey(chatID, lt)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return database.RemoveCustomListItem(ctx, key, idx)
}

// ─────────────────────────────────────────────
// Add handlers
// ─────────────────────────────────────────────

func customAddHandler(lt CustomListType, cmdName string) func(m *telegram.NewMessage) error {
	return func(m *telegram.NewMessage) error {
		text := GetArgs(m)
		if text == "" {
			Reply(m, fmt.Sprintf("⚠️ <b>ᴜsᴀɢᴇ:</b> <code>.%s ਤੇਰੀ ਮਾਂ</code>", cmdName))
			return nil
		}
		_, _ = m.Delete()
		idx := addToCustomList(m.ChatID(), lt, text)
		Reply(m, fmt.Sprintf(
			"✅ <b>ᴀᴅᴅᴇᴅ ᴛᴏ [%s]</b>\n» <code>%s</code>\n» ɪɴᴅᴇx: <code>%d</code>",
			strings.ToUpper(string(lt)), htmlEscape(text), idx,
		))
		return nil
	}
}

var cAddHandler    = customAddHandler(ListCRaid, "cadd")
var cpAddHandler   = customAddHandler(ListCPRaid, "cpadd")
var crrAddHandler  = customAddHandler(ListCRRaid, "crradd")
var cprrAddHandler = customAddHandler(ListCPRRaid, "cprradd")

// ─────────────────────────────────────────────
// List handlers
// ─────────────────────────────────────────────

func customListHandler(lt CustomListType) func(m *telegram.NewMessage) error {
	return func(m *telegram.NewMessage) error {
		_, _ = m.Delete()
		items := getCustomList(m.ChatID(), lt)
		if len(items) == 0 {
			Reply(m, fmt.Sprintf("ℹ️ [%s] ʟɪsᴛ ɪs ᴇᴍᴘᴛʏ. ᴜsᴇ <code>.cadd</code> ᴛᴏ ᴀᴅᴅ.", strings.ToUpper(string(lt))))
			return nil
		}
		var sb strings.Builder
		sb.WriteString(fmt.Sprintf("<b>📋 [%s] ʟɪsᴛ (%d ɪᴛᴇᴍs):</b>\n\n", strings.ToUpper(string(lt)), len(items)))
		for i, item := range items {
			if i >= 25 {
				sb.WriteString(fmt.Sprintf("\n<i>...ᴀɴᴅ %d ᴍᴏʀᴇ</i>", len(items)-25))
				break
			}
			sb.WriteString(fmt.Sprintf("<code>%d.</code> %s\n", i+1, htmlEscape(item)))
		}
		Reply(m, sb.String())
		return nil
	}
}

var cListHandler    = customListHandler(ListCRaid)
var cpListHandler   = customListHandler(ListCPRaid)
var crrListHandler  = customListHandler(ListCRRaid)
var cprrListHandler = customListHandler(ListCPRRaid)

// ─────────────────────────────────────────────
// Remove handlers
// ─────────────────────────────────────────────

func customRemoveHandler(lt CustomListType, cmdName string) func(m *telegram.NewMessage) error {
	return func(m *telegram.NewMessage) error {
		args := GetArgs(m)
		var idx int
		if _, err := fmt.Sscanf(args, "%d", &idx); err != nil || idx < 1 {
			Reply(m, fmt.Sprintf("⚠️ <b>ᴜsᴀɢᴇ:</b> <code>.%s 3</code> (1-indexed)", cmdName))
			return nil
		}
		_, _ = m.Delete()
		ok := removeFromCustomList(m.ChatID(), lt, idx-1)
		if ok {
			Reply(m, fmt.Sprintf("🗑 <b>ʀᴇᴍᴏᴠᴇᴅ ɪᴛᴇᴍ %d ꜰʀᴏᴍ [%s]</b>", idx, strings.ToUpper(string(lt))))
		} else {
			Reply(m, fmt.Sprintf("❌ ɪɴᴅᴇx %d ɴᴏᴛ ꜰᴏᴜɴᴅ ɪɴ [%s]", idx, strings.ToUpper(string(lt))))
		}
		return nil
	}
}

var cRemoveHandler    = customRemoveHandler(ListCRaid, "cremove")
var cpRemoveHandler   = customRemoveHandler(ListCPRaid, "cpremove")
var crrRemoveHandler  = customRemoveHandler(ListCRRaid, "crrremove")
var cprrRemoveHandler = customRemoveHandler(ListCPRRaid, "cprrremove")

// ─────────────────────────────────────────────
// .craid <count> — raid with custom craid list
// ─────────────────────────────────────────────

func craidHandler(m *telegram.NewMessage) error {
	var count int
	fmt.Sscanf(GetArgs(m), "%d", &count)
	if count < 1 {
		Reply(m, "⚠️ <b>ᴜsᴀɢᴇ:</b> <code>.craid 10</code>")
		return nil
	}
	items := getCustomList(m.ChatID(), ListCRaid)
	if len(items) == 0 {
		Reply(m, "❌ ᴄʀᴀɪᴅ ʟɪsᴛ ɪs ᴇᴍᴘᴛʏ. ᴜsᴇ <code>.cadd</code> ꜰɪʀsᴛ.")
		return nil
	}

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
		text := items[rng.Intn(len(items))]
		opts := &telegram.SendOptions{ParseMode: telegram.HTML}
		if replyToID > 0 {
			opts.ReplyID = replyToID
		}
		_, err := m.Client.SendMessage(m.ChatID(), text, opts)
		if err != nil {
			if handleFlood(err) {
				i--
				continue
			}
			time.Sleep(2 * time.Second)
			continue
		}
		time.Sleep(500 * time.Millisecond)
	}
	return nil
}

// ─────────────────────────────────────────────
// .cpraid <count> — porn + custom cpraid text
// ─────────────────────────────────────────────

func cpraidHandler(m *telegram.NewMessage) error {
	var count int
	fmt.Sscanf(GetArgs(m), "%d", &count)
	if count < 1 {
		Reply(m, "⚠️ <b>ᴜsᴀɢᴇ:</b> <code>.cpraid 10</code>")
		return nil
	}
	items := getCustomList(m.ChatID(), ListCPRaid)
	if len(items) == 0 {
		Reply(m, "❌ ᴄᴘʀᴀɪᴅ ʟɪsᴛ ɪs ᴇᴍᴘᴛʏ. ᴜsᴇ <code>.cpadd</code> ꜰɪʀsᴛ.")
		return nil
	}
	return comboPornLoop(m, items, count)
}

// ─────────────────────────────────────────────
// .creplyraid — custom reply raid watcher
// ─────────────────────────────────────────────

func creplyRaidHandler(m *telegram.NewMessage) error {
	if !m.IsReply() {
		Reply(m, "↩️ ʀᴇᴘʟʏ ᴛᴏ ᴛᴀʀɢᴇᴛ ꜰɪʀsᴛ.")
		return nil
	}
	items := getCustomList(m.ChatID(), ListCRRaid)
	if len(items) == 0 {
		Reply(m, "❌ ᴄʀᴇᴘʟʏ ʟɪsᴛ ɪs ᴇᴍᴘᴛʏ. ᴜsᴇ <code>.crradd</code> ꜰɪʀsᴛ.")
		return nil
	}
	r, err := m.GetReplyMessage()
	if err != nil || r == nil {
		Reply(m, "❌ ꜰᴀɪʟᴇᴅ ᴛᴏ ɢᴇᴛ ʀᴇᴘʟɪᴇᴅ ᴍᴇssᴀɢᴇ.")
		return nil
	}

	// Use generic reply raid storage pattern
	addCustomReplyWatcher(m.ChatID(), r.SenderID(), items)
	_, _ = m.Delete()
	Reply(m, fmt.Sprintf(
		"👁 <b>ᴄᴜsᴛᴏᴍ ʀᴇᴘʟʏ ʀᴀɪᴅ ᴀᴄᴛɪᴠᴇ</b>\n» ᴛᴀʀɢᴇᴛ: <code>%d</code>\n» ʟɪsᴛ: %d ɪᴛᴇᴍs",
		r.SenderID(), len(items),
	))
	return nil
}

// ─────────────────────────────────────────────
// .cpreplyraid — custom porn + reply watcher
// ─────────────────────────────────────────────

func cpreplyRaidHandler(m *telegram.NewMessage) error {
	if !m.IsReply() {
		Reply(m, "↩️ ʀᴇᴘʟʏ ᴛᴏ ᴛᴀʀɢᴇᴛ ꜰɪʀsᴛ.")
		return nil
	}
	items := getCustomList(m.ChatID(), ListCPRRaid)
	if len(items) == 0 {
		Reply(m, "❌ ᴄᴘʀᴇᴘʟʏ ʟɪsᴛ ɪs ᴇᴍᴘᴛʏ. ᴜsᴇ <code>.cprradd</code> ꜰɪʀsᴛ.")
		return nil
	}
	r, err := m.GetReplyMessage()
	if err != nil || r == nil {
		Reply(m, "❌ ꜰᴀɪʟᴇᴅ ᴛᴏ ɢᴇᴛ ʀᴇᴘʟɪᴇᴅ ᴍᴇssᴀɢᴇ.")
		return nil
	}
	setComboWatcher(m.ChatID(), r.SenderID(), items, "CUSTOM_PORN")
	_, _ = m.Delete()
	Reply(m, fmt.Sprintf(
		"👁 <b>ᴄᴜsᴛᴏᴍ ᴘᴏʀɴ ʀᴇᴘʟʏ ʀᴀɪᴅ ᴀᴄᴛɪᴠᴇ</b>\n» ᴛᴀʀɢᴇᴛ: <code>%d</code>",
		r.SenderID(),
	))
	return nil
}

// ─────────────────────────────────────────────
// Custom Reply Watcher for .creplyraid
// ─────────────────────────────────────────────

type customReplyWatcher struct {
	targetUID int64
	items     []string
}

var (
	customReplyWatchers   = make(map[int64]customReplyWatcher)
	customReplyWatchersMu = make(map[int64]struct{})
)

func addCustomReplyWatcher(chatID, uid int64, items []string) {
	customReplyWatchers[chatID] = customReplyWatcher{targetUID: uid, items: items}
	go database.SaveWatcher(chatID, uid, "creplyraid", items)
}

// TriggerCustomReplyRaid — called from module.go on every incoming message
func TriggerCustomReplyRaid(m *telegram.NewMessage) {
	chatID := m.ChatID()
	w, ok := customReplyWatchers[chatID]
	if !ok || m.SenderID() != w.targetUID {
		return
	}
	delete(customReplyWatchers, chatID)

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	text := w.items[rng.Intn(len(w.items))]

	_, _ = m.Client.SendMessage(chatID, text, &telegram.SendOptions{
		ParseMode: telegram.HTML,
		ReplyID:   int32(m.ID),
	})
}

// ─────────────────────────────────────────────
// REGISTER
// ─────────────────────────────────────────────

func init() {
	Register(ModuleInfo{
		Name:        "CustomRaid",
		Description: "DB-backed custom raid lists — add/list/remove + raid",
		Commands: []CommandInfo{
			// Add
			{Pattern: "cadd",    Handler: cAddHandler,    Sudo: true},
			{Pattern: "cpadd",   Handler: cpAddHandler,   Sudo: true},
			{Pattern: "crradd",  Handler: crrAddHandler,  Sudo: true},
			{Pattern: "cprradd", Handler: cprrAddHandler, Sudo: true},
			// List
			{Pattern: "clist",    Handler: cListHandler,    Sudo: true},
			{Pattern: "cplist",   Handler: cpListHandler,   Sudo: true},
			{Pattern: "crrlist",  Handler: crrListHandler,  Sudo: true},
			{Pattern: "cprrlist", Handler: cprrListHandler, Sudo: true},
			// Remove
			{Pattern: "cremove",    Handler: cRemoveHandler,    Sudo: true},
			{Pattern: "cpremove",   Handler: cpRemoveHandler,   Sudo: true},
			{Pattern: "crrremove",  Handler: crrRemoveHandler,  Sudo: true},
			{Pattern: "cprrremove", Handler: cprrRemoveHandler, Sudo: true},
			// Raid
			{Pattern: "craid",        Handler: craidHandler,       Sudo: true},
			{Pattern: "cpraid",       Handler: cpraidHandler,      Sudo: true},
			{Pattern: "creplyraid",   Handler: creplyRaidHandler,  Sudo: true},
			{Pattern: "cpreplyraid",  Handler: cpreplyRaidHandler, Sudo: true},
		},
	})
}
