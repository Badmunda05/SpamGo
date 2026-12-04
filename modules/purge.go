package modules

import (
	"fmt"
	"strings"
	"time"

	"github.com/amarnathcjd/gogram/telegram"
)

/*
	PbxGo Purge Module
	.ppurge              — delete messages from reply → current (ID range)
	.ppurgeme  <count>   — delete last N of your own messages
	.ppurgeuser [count]  — delete last N messages of replied user
	.ddel                — delete the replied message + command
	.sd  <sec> <text>    — self-destruct message after N seconds
	.selfdestruct <sec> <text>
*/

// ─────────────────────────────────────────────
// .ppurge — delete messages in reply→current range
// ─────────────────────────────────────────────

func ppurgeHandler(m *telegram.NewMessage) error {
	if !m.IsReply() {
		Reply(m, "↩️ ʀᴇᴘʟʏ ᴛᴏ ᴛʜᴇ ꜰɪʀsᴛ ᴍᴇssᴀɢᴇ ʏᴏᴜ ᴡᴀɴᴛ ᴅᴇʟᴇᴛᴇᴅ.")
		return nil
	}

	replyMsg, err := m.GetReplyMessage()
	if err != nil || replyMsg == nil {
		Reply(m, "❌ ꜰᴀɪʟᴇᴅ ᴛᴏ ɢᴇᴛ ʀᴇᴘʟɪᴇᴅ ᴍᴇssᴀɢᴇ.")
		return nil
	}

	fromID := int32(replyMsg.ID)
	toID   := int32(m.ID)
	chatID := m.ChatID()

	if toID <= fromID {
		Reply(m, "❌ ɪɴᴠᴀʟɪᴅ ʀᴀɴɢᴇ.")
		return nil
	}

	total := int(toID - fromID + 1)

	// Build ID list in chunks of 100
	for start := fromID; start <= toID; start += 100 {
		end := start + 100
		if end > toID+1 {
			end = toID + 1
		}
		chunk := make([]int32, 0, end-start)
		for id := start; id < end; id++ {
			chunk = append(chunk, id)
		}
		_, _ = m.Client.DeleteMessages(chatID, chunk)
		time.Sleep(200 * time.Millisecond)
	}

	status, _ := Reply(m, fmt.Sprintf(
		"🧹 <b>ᴘᴜʀɢᴇᴅ ~%d ᴍᴇssᴀɢᴇs</b> (ʀᴀɴɢᴇ: %d→%d)",
		total, fromID, toID,
	))
	time.Sleep(3 * time.Second)
	if status != nil {
		_, _ = m.Client.DeleteMessages(chatID, []int32{int32(status.ID)})
	}
	return nil
}

// ─────────────────────────────────────────────
// .ppurgeme <count> — delete last N of your own messages
// Fetches recent history and filters by own sender ID
// ─────────────────────────────────────────────

func ppurgemeHandler(m *telegram.NewMessage) error {
	args := GetArgs(m)
	if args == "" {
		Reply(m, "⚠️ <b>ᴜsᴀɢᴇ:</b> <code>.ppurgeme 20</code>")
		return nil
	}
	var count int
	fmt.Sscanf(args, "%d", &count)
	if count < 1 || count > 500 {
		Reply(m, "❌ ᴄᴏᴜɴᴛ: 1–500.")
		return nil
	}

	chatID := m.ChatID()
	_, _ = m.Delete()

	me, err := m.Client.GetMe()
	if err != nil {
		Reply(m, "❌ ꜰᴀɪʟᴇᴅ ᴛᴏ ɢᴇᴛ sᴇʟꜰ.")
		return nil
	}
	myID := me.ID

	// Pull batches of history and filter by own ID
	ids  := make([]int32, 0, count)
	fetch := count * 3 // overfetch since not all msgs will be ours
	if fetch > 500 {
		fetch = 500
	}
	msgs, err := m.Client.GetHistory(chatID, &telegram.HistoryOption{Limit: int32(fetch)})
	if err == nil {
		for _, msg := range msgs {
			if msg.SenderID() == myID {
				ids = append(ids, int32(msg.ID))
				if len(ids) >= count {
					break
				}
			}
		}
	}

	for start := 0; start < len(ids); start += 100 {
		end := start + 100
		if end > len(ids) {
			end = len(ids)
		}
		_, _ = m.Client.DeleteMessages(chatID, ids[start:end])
		time.Sleep(200 * time.Millisecond)
	}

	status, _ := Reply(m, fmt.Sprintf("🧹 <b>ᴘᴜʀɢᴇᴅ %d ᴏꜰ ʏᴏᴜʀ ᴍᴇssᴀɢᴇs.</b>", len(ids)))
	time.Sleep(2 * time.Second)
	if status != nil {
		_, _ = m.Client.DeleteMessages(chatID, []int32{int32(status.ID)})
	}
	return nil
}

// ─────────────────────────────────────────────
// .ppurgeuser [count] — delete last N messages of replied user
// ─────────────────────────────────────────────

func ppurgeuserHandler(m *telegram.NewMessage) error {
	if !m.IsReply() {
		Reply(m, "↩️ ʀᴇᴘʟʏ ᴛᴏ ᴛᴀʀɢᴇᴛ ᴜsᴇʀ's ᴍᴇssᴀɢᴇ.")
		return nil
	}

	replyMsg, err := m.GetReplyMessage()
	if err != nil || replyMsg == nil {
		Reply(m, "❌ ꜰᴀɪʟᴇᴅ ᴛᴏ ɢᴇᴛ ʀᴇᴘʟɪᴇᴅ ᴍᴇssᴀɢᴇ.")
		return nil
	}

	targetID := replyMsg.SenderID()
	chatID   := m.ChatID()

	var count int
	fmt.Sscanf(GetArgs(m), "%d", &count)
	if count < 1 {
		count = 100
	}
	if count > 500 {
		count = 500
	}

	_, _ = m.Delete()

	fetch := count * 3
	if fetch > 500 {
		fetch = 500
	}
	msgs, err := m.Client.GetHistory(chatID, &telegram.HistoryOption{Limit: int32(fetch)})
	ids := make([]int32, 0, count)
	if err == nil {
		for _, msg := range msgs {
			if msg.SenderID() == targetID {
				ids = append(ids, int32(msg.ID))
				if len(ids) >= count {
					break
				}
			}
		}
	}

	for start := 0; start < len(ids); start += 100 {
		end := start + 100
		if end > len(ids) {
			end = len(ids)
		}
		_, _ = m.Client.DeleteMessages(chatID, ids[start:end])
		time.Sleep(200 * time.Millisecond)
	}

	status, _ := Reply(m, fmt.Sprintf("🧹 <b>ᴘᴜʀɢᴇᴅ %d ᴍᴇssᴀɢᴇs ᴏꜰ ᴛᴀʀɢᴇᴛ.</b>", len(ids)))
	time.Sleep(2 * time.Second)
	if status != nil {
		_, _ = m.Client.DeleteMessages(chatID, []int32{int32(status.ID)})
	}
	return nil
}

// ─────────────────────────────────────────────
// .ddel — delete the replied message + command
// ─────────────────────────────────────────────

func ddelHandler(m *telegram.NewMessage) error {
	if !m.IsReply() {
		Reply(m, "↩️ ʀᴇᴘʟʏ ᴛᴏ ᴀ ᴍᴇssᴀɢᴇ ᴛᴏ ᴅᴇʟᴇᴛᴇ ɪᴛ.")
		return nil
	}

	replyMsg, err := m.GetReplyMessage()
	if err != nil || replyMsg == nil {
		Reply(m, "❌ ꜰᴀɪʟᴇᴅ ᴛᴏ ɢᴇᴛ ʀᴇᴘʟɪᴇᴅ ᴍᴇssᴀɢᴇ.")
		return nil
	}

	_, _ = m.Client.DeleteMessages(m.ChatID(), []int32{
		int32(replyMsg.ID),
		int32(m.ID),
	})
	return nil
}

// ─────────────────────────────────────────────
// .sd <seconds> <text> — self-destruct message
// ─────────────────────────────────────────────

func selfdestructHandler(m *telegram.NewMessage) error {
	args := strings.SplitN(GetArgs(m), " ", 2)
	if len(args) < 2 {
		Reply(m, "⚠️ <b>ᴜsᴀɢᴇ:</b> <code>.sd 10 Hello World!</code>")
		return nil
	}

	var seconds int
	fmt.Sscanf(args[0], "%d", &seconds)
	if seconds < 1 {
		seconds = 5
	}

	_, _ = m.Delete()

	sent, err := m.Client.SendMessage(m.ChatID(), args[1], &telegram.SendOptions{
		ParseMode: telegram.HTML,
	})
	if err != nil || sent == nil {
		return nil
	}

	go func() {
		time.Sleep(time.Duration(seconds) * time.Second)
		_, _ = m.Client.DeleteMessages(m.ChatID(), []int32{int32(sent.ID)})
	}()

	return nil
}

// ─────────────────────────────────────────────
// REGISTER
// ─────────────────────────────────────────────

func init() {
	Register(ModuleInfo{
		Name:        "Purge",
		Description: "Bulk delete commands",
		Commands: []CommandInfo{
			{Pattern: "ppurge",       Handler: ppurgeHandler,       Sudo: true},
			{Pattern: "ppurgeme",     Handler: ppurgemeHandler,     Sudo: true},
			{Pattern: "ppurgeuser",   Handler: ppurgeuserHandler,   Sudo: true},
			{Pattern: "ddel",         Handler: ddelHandler,         Sudo: true},
			{Pattern: "sd",           Handler: selfdestructHandler, Sudo: true},
			{Pattern: "selfdestruct", Handler: selfdestructHandler, Sudo: true},
		},
	})
}
