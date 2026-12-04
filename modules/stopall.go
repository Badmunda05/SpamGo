package modules

import (
	"pbxgo/database"

	"github.com/amarnathcjd/gogram/telegram"
)

/*
	Stop Commands — one file for all stop handlers

	.stopspam        — stop active spam loop
	.stopreplyraid   — stop replyraid / hreplyraid / ereplyraid / punreplyraid watcher
	.stoprr          — alias for stopreplyraid
	.stoppreplyraid  — stop preplyraid watcher (porn+text+reply)
	.stopprr         — alias for stoppreplyraid
	.stopppr         — stop pprraid / hprraid / eprraid (combo porn reply) watcher
	.stopcreplyraid  — stop creplyraid (custom list reply) watcher
	.stopcpreplyraid — stop cpreplyraid (custom porn reply) watcher
	.stopraid        — stop active raid + ALL reply watchers in this chat
	.stopgalispam    — (in galispam.go)
*/

// ─────────────────────────────────────────────
// .stoppreplyraid / .stopprr — stop preplyraid watcher
// ─────────────────────────────────────────────

func stopPReplyRaidHandler(m *telegram.NewMessage) error {
	chatID := m.ChatID()
	_, _ = m.Delete()

	pornWatchersMu.Lock()
	_, active := pornWatchers[chatID]
	if active {
		delete(pornWatchers, chatID)
	}
	pornWatchersMu.Unlock()

	if active {
		go database.DeleteWatcher(chatID, "preplyraid")
		Reply(m, "🛑 <b>ᴘʀᴇᴘʟʏʀᴀɪᴅ sᴛᴏᴘᴘᴇᴅ!</b>")
	} else {
		Reply(m, "ℹ️ ɴᴏ ᴀᴄᴛɪᴠᴇ ᴘʀᴇᴘʟʏʀᴀɪᴅ ɪɴ ᴛʜɪs ᴄʜᴀᴛ.")
	}
	return nil
}

// ─────────────────────────────────────────────
// .stopppr — stop pprraid / hprraid / eprraid combo watcher
// ─────────────────────────────────────────────

func stopComboPReplyHandler(m *telegram.NewMessage) error {
	chatID := m.ChatID()
	_, _ = m.Delete()

	comboWatchersMu.Lock()
	_, active := comboWatchers[chatID]
	if active {
		delete(comboWatchers, chatID)
	}
	comboWatchersMu.Unlock()

	if active {
		Reply(m, "🛑 <b>ᴄᴏᴍʙᴏ ᴘᴏʀɴ ʀᴇᴘʟʏ ʀᴀɪᴅ sᴛᴏᴘᴘᴇᴅ!</b>")
	} else {
		Reply(m, "ℹ️ ɴᴏ ᴀᴄᴛɪᴠᴇ ᴄᴏᴍʙᴏ ʀᴇᴘʟʏ ᴡᴀᴛᴄʜᴇʀ.")
	}
	return nil
}

// ─────────────────────────────────────────────
// .stopcreplyraid — stop creplyraid custom watcher
// ─────────────────────────────────────────────

func stopCReplyRaidHandler(m *telegram.NewMessage) error {
	chatID := m.ChatID()
	_, _ = m.Delete()

	_, active := customReplyWatchers[chatID]
	if active {
		delete(customReplyWatchers, chatID)
		go database.DeleteWatcher(chatID, "creplyraid")
		Reply(m, "🛑 <b>ᴄᴜsᴛᴏᴍ ʀᴇᴘʟʏ ʀᴀɪᴅ sᴛᴏᴘᴘᴇᴅ!</b>")
	} else {
		Reply(m, "ℹ️ ɴᴏ ᴀᴄᴛɪᴠᴇ ᴄᴜsᴛᴏᴍ ʀᴇᴘʟʏ ᴡᴀᴛᴄʜᴇʀ.")
	}
	return nil
}

// ─────────────────────────────────────────────
// .stopcpreplyraid — stop cpreplyraid (custom+porn) watcher
// (uses comboWatchers map, same as pprraid/hprraid/eprraid)
// ─────────────────────────────────────────────

func stopCPReplyRaidHandler(m *telegram.NewMessage) error {
	return stopComboPReplyHandler(m)
}

// ─────────────────────────────────────────────
// .stopraid — nuclear: stop raid loop + ALL reply watchers
// ─────────────────────────────────────────────

func stopAllRaidHandler(m *telegram.NewMessage) error {
	chatID := m.ChatID()
	_, _ = m.Delete()

	// Stop raid loop
	setRaidStopped(chatID)

	// Clear normal reply raid watcher
	replyRaidWatchersMu.Lock()
	if cancel, ok := replyRaidWatchers[chatID]; ok {
		cancel()
		delete(replyRaidWatchers, chatID)
	}
	replyRaidWatchersMu.Unlock()

	// Clear porn reply watcher
	pornWatchersMu.Lock()
	delete(pornWatchers, chatID)
	pornWatchersMu.Unlock()

	// Clear combo watcher
	comboWatchersMu.Lock()
	delete(comboWatchers, chatID)
	comboWatchersMu.Unlock()

	// Clear custom reply watcher
	delete(customReplyWatchers, chatID)

	// Delete ALL watchers for this chat from DB
	go database.DeleteAllWatchers(chatID)
	go database.DeleteRaid(chatID)

	Reply(m, "🛑 <b>ᴀʟʟ ʀᴀɪᴅs + ʀᴇᴘʟʏ ᴡᴀᴛᴄʜᴇʀs sᴛᴏᴘᴘᴇᴅ!</b>")
	return nil
}

// ─────────────────────────────────────────────
// REGISTER
// ─────────────────────────────────────────────

func init() {
	Register(ModuleInfo{
		Name:        "StopAll",
		Description: "Stop commands for all raids, spam and reply watchers",
		Commands: []CommandInfo{
			// replyraid/hreplyraid/ereplyraid/punreplyraid = replyRaidWatchers
			{Pattern: "stopreplyraid",   Handler: stopReplyRaidHandler,    Sudo: true},
			{Pattern: "stoprr",          Handler: stopReplyRaidHandler,    Sudo: true},
			// preplyraid = porn reply watcher (pornWatchers)
			{Pattern: "stoppreplyraid",  Handler: stopPReplyRaidHandler,   Sudo: true},
			{Pattern: "stopprr",         Handler: stopPReplyRaidHandler,   Sudo: true},
			// pprraid/hprraid/eprraid = combo porn reply watcher (comboWatchers)
			{Pattern: "stopppr",         Handler: stopComboPReplyHandler,  Sudo: true},
			{Pattern: "stophpr",         Handler: stopComboPReplyHandler,  Sudo: true},
			{Pattern: "stopepr",         Handler: stopComboPReplyHandler,  Sudo: true},
			{Pattern: "stopcreplyraid",  Handler: stopCReplyRaidHandler,   Sudo: true},
			{Pattern: "stopcpreplyraid", Handler: stopCPReplyRaidHandler,  Sudo: true},
			{Pattern: "stopraid",        Handler: stopAllRaidHandler,      Sudo: true},
		},
	})
}
