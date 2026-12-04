package modules

import (
	"fmt"
	"math/rand"
	"strings"
	"time"

	"pbxgo/config"

	"github.com/amarnathcjd/gogram/telegram"
)

/*
	Remote Raid Module
	Allows sending ANY raid/spam to a remote group from DM or another chat.

	Syntax: .<command> <args> <chatID>
	chatID must be numeric (negative for groups).

	Remote-aware commands:
	.rspam  <text> <count> <chatID>
	.rraid  <count> <chatID>
	.rpraid <count> <chatID>
	.rreplyraid <count> <chatID>  — sends to chatID but watches in current chat

	.stopremote <chatID> — stop active raid in remote chat

	General remote wrapper for EXISTING commands:
	Append a negative chatID as the LAST argument to any existing command.
	This module also adds the DM-to-group "bridge" so if the bot is not in
	the target group, a helpful error is shown instead of silently failing.
*/

// remoteRaidLoop — generalized remote loop
func remoteRaidLoop(
	m *telegram.NewMessage,
	chatID int64,
	count int,
	pool []string,
	delay time.Duration,
) {
	setRaidActive(chatID)
	defer setRaidStopped(chatID)

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	for i := 0; i < count; i++ {
		if !isRaidActive(chatID) {
			break
		}
		text := pool[rng.Intn(len(pool))]
		_, err := m.Client.SendMessage(chatID, text, &telegram.SendOptions{ParseMode: telegram.HTML})
		if err != nil {
			errStr := strings.ToUpper(err.Error())
			if strings.Contains(errStr, "FLOOD_WAIT") {
				wait := extractFloodWait(errStr)
				if wait <= 0 {
					wait = 5
				}
				time.Sleep(time.Duration(wait+1) * time.Second)
				i--
				continue
			}
			if strings.Contains(errStr, "CHAT_WRITE_FORBIDDEN") ||
				strings.Contains(errStr, "CHANNEL_PRIVATE") ||
				strings.Contains(errStr, "USER_NOT_PARTICIPANT") {
				Reply(m, fmt.Sprintf(
					"❌ <b>ʙᴏᴛ ɴᴏᴛ ɪɴ ᴛʜᴇ ɢʀᴏᴜᴘ</b> <code>%d</code>.\nᴀᴅᴅ ᴛʜᴇ ᴀᴄᴄᴏᴜɴᴛ ꜰɪʀsᴛ.", chatID))
				return
			}
			time.Sleep(1 * time.Second)
		}
		time.Sleep(delay)
	}
}

// ─────────────────────────────────────────────
// .rspam <text> <count> <chatID>
// ─────────────────────────────────────────────

func rspamHandler(m *telegram.NewMessage) error {
	args := strings.Fields(GetArgs(m))
	if len(args) < 3 {
		Reply(m, "⚠️ <b>ᴜsᴀɢᴇ:</b> <code>.rspam Hello 20 -1001234567890</code>")
		return nil
	}

	var chatID int64
	var count int
	fmt.Sscanf(args[len(args)-1], "%d", &chatID)
	fmt.Sscanf(args[len(args)-2], "%d", &count)
	text := strings.Join(args[:len(args)-2], " ")

	if chatID >= 0 || count < 1 || text == "" {
		Reply(m, "⚠️ <b>ᴜsᴀɢᴇ:</b> <code>.rspam Hello 20 -1001234567890</code>")
		return nil
	}

	_, _ = m.Delete()
	Reply(m, fmt.Sprintf(
		"🚀 <b>ʀᴇᴍᴏᴛᴇ sᴘᴀᴍ ꜱᴛᴀʀᴛᴇᴅ</b>\n» ᴄʜᴀᴛ: <code>%d</code> × %d",
		chatID, count,
	))

	go func() {
		setSpamActive(chatID)
		defer setSpamStopped(chatID)
		for i := 0; i < count; i++ {
			if !isSpamActive(chatID) {
				break
			}
			_, err := m.Client.SendMessage(chatID, text, &telegram.SendOptions{ParseMode: telegram.HTML})
			if err != nil {
				errStr := strings.ToUpper(err.Error())
				if strings.Contains(errStr, "FLOOD_WAIT") {
					wait := extractFloodWait(errStr)
					if wait <= 0 {
						wait = 5
					}
					time.Sleep(time.Duration(wait+1) * time.Second)
					i--
					continue
				}
				if strings.Contains(errStr, "FORBIDDEN") || strings.Contains(errStr, "PRIVATE") {
					Reply(m, fmt.Sprintf("❌ ʙᴏᴛ ɴᴏᴛ ɪɴ <code>%d</code>.", chatID))
					return
				}
			}
			time.Sleep(400 * time.Millisecond)
		}
	}()
	return nil
}

// ─────────────────────────────────────────────
// .rraid <count> <chatID> — remote hindi raid
// ─────────────────────────────────────────────

func rraidHandler(m *telegram.NewMessage) error {
	args := strings.Fields(GetArgs(m))
	if len(args) < 2 {
		Reply(m, "⚠️ <b>ᴜsᴀɢᴇ:</b> <code>.rraid 20 -1001234567890</code>")
		return nil
	}
	var count int
	var chatID int64
	fmt.Sscanf(args[0], "%d", &count)
	fmt.Sscanf(args[1], "%d", &chatID)
	if count < 1 || chatID >= 0 {
		Reply(m, "⚠️ <code>chatID</code> ᴍᴜsᴛ ʙᴇ ɴᴇɢᴀᴛɪᴠᴇ (ɢʀᴏᴜᴘ).")
		return nil
	}
	_, _ = m.Delete()
	Reply(m, fmt.Sprintf("🚀 <b>ʀᴇᴍᴏᴛᴇ ʜɪɴᴅɪ ʀᴀɪᴅ</b>\n» <code>%d</code> × %d", chatID, count))
	go remoteRaidLoop(m, chatID, count, config.RAID, 450*time.Millisecond)
	return nil
}

// ─────────────────────────────────────────────
// .rpraid <count> <chatID> — remote punjabi raid
// ─────────────────────────────────────────────

func rpraidHandler(m *telegram.NewMessage) error {
	args := strings.Fields(GetArgs(m))
	if len(args) < 2 {
		Reply(m, "⚠️ <b>ᴜsᴀɢᴇ:</b> <code>.rpraid 20 -1001234567890</code>")
		return nil
	}
	var count int
	var chatID int64
	fmt.Sscanf(args[0], "%d", &count)
	fmt.Sscanf(args[1], "%d", &chatID)
	if count < 1 || chatID >= 0 {
		Reply(m, "⚠️ <code>chatID</code> ᴍᴜsᴛ ʙᴇ ɴᴇɢᴀᴛɪᴠᴇ.")
		return nil
	}
	_, _ = m.Delete()
	Reply(m, fmt.Sprintf("🚀 <b>ʀᴇᴍᴏᴛᴇ ᴘᴜɴᴊᴀʙɪ ʀᴀɪᴅ</b>\n» <code>%d</code> × %d", chatID, count))
	go remoteRaidLoop(m, chatID, count, config.PUNRAID, 450*time.Millisecond)
	return nil
}

// ─────────────────────────────────────────────
// .stopremote <chatID> — stop active raid in remote chat
// ─────────────────────────────────────────────

func stopRemoteHandler(m *telegram.NewMessage) error {
	args := GetArgs(m)
	var chatID int64
	fmt.Sscanf(args, "%d", &chatID)
	if chatID == 0 {
		Reply(m, "⚠️ <b>ᴜsᴀɢᴇ:</b> <code>.stopremote -1001234567890</code>")
		return nil
	}
	_, _ = m.Delete()
	setRaidStopped(chatID)
	setSpamStopped(chatID)
	Reply(m, fmt.Sprintf("🛑 <b>sᴛᴏᴘᴘᴇᴅ ᴀʟʟ ɪɴ</b> <code>%d</code>", chatID))
	return nil
}

// ─────────────────────────────────────────────
// REGISTER
// ─────────────────────────────────────────────

func init() {
	Register(ModuleInfo{
		Name:        "RemoteRaid",
		Description: "Send raids to remote groups from DM",
		Commands: []CommandInfo{
			{Pattern: "rspam",      Handler: rspamHandler,      Sudo: true},
			{Pattern: "rraid",      Handler: rraidHandler,      Sudo: true},
			{Pattern: "rpraid",     Handler: rpraidHandler,     Sudo: true},
			{Pattern: "stopremote", Handler: stopRemoteHandler, Sudo: true},
		},
	})
}
