package modules

import (
	"fmt"
	"math/rand"
	"sync"
	"time"

	"pbxgo/config"
	"pbxgo/database"

	"github.com/amarnathcjd/gogram/telegram"
)

/*
PbxGo Porn Module
Created By: BadMunda
*/

// ─────────────────────────────────────────────
// Porn Reply Raid Watcher
// ─────────────────────────────────────────────

type pornWatcherSession struct {
	targetUserID int64
}

var (
	pornWatchers   = make(map[int64]pornWatcherSession)
	pornWatchersMu sync.Mutex
)

// ─────────────────────────────────────────────
// .pspam — ONLY Porn Video Spam (No Text)
// ─────────────────────────────────────────────

func pspamHandler(m *telegram.NewMessage) error {
	args := GetArgs(m)
	var count int
	fmt.Sscanf(args, "%d", &count)
	if count < 1 {
		count = 5
	}

	// Fetch reply ID
	var replyToID int32
	if m.IsReply() {
		if replyMsg, err := m.GetReplyMessage(); err == nil && replyMsg != nil {
			replyToID = int32(replyMsg.ID)
		}
	}

	_, _ = m.Delete()
	setSpamActive(m.ChatID())
	defer setSpamStopped(m.ChatID())

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))

	for i := 0; i < count; i++ {
		if !isSpamActive(m.ChatID()) {
			break
		}

		videoURL := config.PORNVIDEOS[rng.Intn(len(config.PORNVIDEOS))]

		videoOpts := &telegram.MediaOptions{}
		if replyToID > 0 {
			videoOpts.ReplyID = replyToID
		}

		_, err := m.Client.SendMedia(m.ChatID(), videoURL, videoOpts)
		if err != nil {
			if handleFlood(err) {
				i--
				continue
			}
			time.Sleep(3 * time.Second)
			continue
		}

		time.Sleep(900 * time.Millisecond) // good delay for video spam
	}
	return nil
}

// ─────────────────────────────────────────────
// .praid — Video + Text (Caption) Combined
// ─────────────────────────────────────────────

func praidHandler(m *telegram.NewMessage) error {
	args := GetArgs(m)
	var count int
	fmt.Sscanf(args, "%d", &count)
	if count < 1 {
		Reply(m, "❌ ᴄᴏᴜɴᴛ ᴍᴜsᴛ ʙᴇ ᴀᴛ ʟᴇᴀsᴛ 1.")
		return nil
	}

	// Fetch reply BEFORE delete
	var replyToID int32
	var targetID int64
	var targetName string
	if m.IsReply() {
		if replyMsg, err := m.GetReplyMessage(); err == nil && replyMsg != nil {
			replyToID = int32(replyMsg.ID)
			targetID = replyMsg.SenderID()
			targetName = fmt.Sprintf("%d", targetID)
			if s := replyMsg.Sender; s != nil && s.FirstName != "" {
				targetName = s.FirstName
			}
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

		baseText := config.PORNTEXT[rng.Intn(len(config.PORNTEXT))]
		// Prepend mention if reply target exists
		var text string
		if targetID != 0 {
			text = fmt.Sprintf(`<a href="tg://user?id=%d">%s</a> %s`,
				targetID, htmlEscape(targetName), baseText)
		} else {
			text = baseText
		}
		videoURL := config.PORNVIDEOS[rng.Intn(len(config.PORNVIDEOS))]

		videoOpts := &telegram.MediaOptions{
			Caption:   text,
			ParseMode: telegram.HTML,
		}

		if replyToID > 0 {
			videoOpts.ReplyID = replyToID
		}

		sent, err := m.Client.SendMedia(m.ChatID(), videoURL, videoOpts)
		if err != nil {
			if handleFlood(err) {
				i--
				continue
			}
			// Fallback: send media without caption, then text separately
			sentFB, err2 := m.Client.SendMedia(m.ChatID(), videoURL, &telegram.MediaOptions{
				ReplyID: replyToID,
			})
			if err2 == nil {
				time.Sleep(300 * time.Millisecond)
				textOpts := &telegram.SendOptions{ParseMode: telegram.HTML}
				if sentFB != nil {
					textOpts.ReplyID = int32(sentFB.ID)
				}
				_, _ = m.Client.SendMessage(m.ChatID(), text, textOpts)
			}
			time.Sleep(1300 * time.Millisecond)
			continue
		}
		// Verify caption was sent; if not, send text separately
		_ = sent
		time.Sleep(1300 * time.Millisecond)
	}
	return nil
}

// ─────────────────────────────────────────────
// .preplyraid — Watcher (Video + Text Reply)
// ─────────────────────────────────────────────

func pornReplyRaidHandler(m *telegram.NewMessage) error {
	if !m.IsReply() {
		Reply(m, "↩️ ʀᴇᴘʟʏ ᴛᴏ ᴛʜᴇ ᴛᴀʀɢᴇᴛ ᴜsᴇʀ's ᴍᴇssᴀɢᴇ ꜰɪʀsᴛ.")
		return nil
	}

	replyMsg, err := m.GetReplyMessage()
	if err != nil || replyMsg == nil {
		Reply(m, "❌ ꜰᴀɪʟᴇᴅ ᴛᴏ ɢᴇᴛ ʀᴇᴘʟɪᴇᴅ ᴍᴇssᴀɢᴇ.")
		return nil
	}

	targetUserID := replyMsg.SenderID()
	chatID := m.ChatID()

	pornWatchersMu.Lock()
	pornWatchers[chatID] = pornWatcherSession{targetUserID: targetUserID}
	pornWatchersMu.Unlock()
	go database.SaveWatcher(chatID, targetUserID, "preplyraid", nil)

	_, _ = m.Delete()
	_, _ = m.Client.SendMessage(chatID, fmt.Sprintf(
		"👁 <b>ᴘʀᴇᴘʟʏʀᴀɪᴅ ᴀᴄᴛɪᴠᴇ</b>\n» ᴛᴀʀɢᴇᴛ: <code>%d</code>\n» ᴡᴀɪᴛɪɴɢ ꜰᴏʀ ɴᴇxᴛ ᴍᴇssᴀɢᴇ...",
		targetUserID,
	), &telegram.SendOptions{ParseMode: telegram.HTML})
	return nil
}

// Trigger on target message
func TriggerPReplyRaidIfActive(m *telegram.NewMessage) {
	chatID := m.ChatID()
	senderID := m.SenderID()

	pornWatchersMu.Lock()
	session, active := pornWatchers[chatID]
	pornWatchersMu.Unlock()

	if !active || senderID != session.targetUserID {
		return
	}

	// Keep watcher ACTIVE — fires on every target message until .stopreplyraid
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))

	baseText := config.PORNTEXT[rng.Intn(len(config.PORNTEXT))]
	videoURL := config.PORNVIDEOS[rng.Intn(len(config.PORNVIDEOS))]

	// Mention sender in preplyraid response
	name := fmt.Sprintf("%d", senderID)
	if m.Sender != nil && m.Sender.FirstName != "" {
		name = m.Sender.FirstName
	}
	caption := fmt.Sprintf(`<a href="tg://user?id=%d">%s</a> %s`, senderID, htmlEscape(name), baseText)

	_, err := m.Client.SendMedia(chatID, videoURL, &telegram.MediaOptions{
		Caption:   caption,
		ParseMode: telegram.HTML,
		ReplyID:   int32(m.ID),
	})
	if err != nil {
		// Fallback: send without caption, then text separately
		_, _ = m.Client.SendMedia(chatID, videoURL, &telegram.MediaOptions{ReplyID: int32(m.ID)})
		_, _ = m.Client.SendMessage(chatID, caption, &telegram.SendOptions{
			ParseMode: telegram.HTML,
			ReplyID:   int32(m.ID),
		})
	}
}

// ─────────────────────────────────────────────
// .pporn <count> — Punjabi text + porn video + mention (if reply)
// ─────────────────────────────────────────────

func ppornHandler(m *telegram.NewMessage) error {
	var count int
	fmt.Sscanf(GetArgs(m), "%d", &count)
	if count < 1 {
		Reply(m, "⚠️ <b>ᴜsᴀɢᴇ:</b> <code>.pporn 10</code>")
		return nil
	}

	target, replyToID := GetReplyTarget(m)
	_, _ = m.Delete()
	setSpamActive(m.ChatID())
	defer setSpamStopped(m.ChatID())

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))

	for i := 0; i < count; i++ {
		if !isSpamActive(m.ChatID()) {
			break
		}
		baseText := config.PUNRAID[rng.Intn(len(config.PUNRAID))]
		caption := WithMention(target, baseText)
		videoURL := config.PORNVIDEOS[rng.Intn(len(config.PORNVIDEOS))]

		opts := &telegram.MediaOptions{
			Caption:   caption,
			ParseMode: telegram.HTML,
		}
		if replyToID > 0 {
			opts.ReplyID = replyToID
		}
		_, err := m.Client.SendMedia(m.ChatID(), videoURL, opts)
		if err != nil {
			if handleFlood(err) {
				i--
				continue
			}
			// Fallback: media then text
			_, _ = m.Client.SendMedia(m.ChatID(), videoURL, &telegram.MediaOptions{ReplyID: replyToID})
			_, _ = m.Client.SendMessage(m.ChatID(), caption, &telegram.SendOptions{
				ParseMode: telegram.HTML,
				ReplyID:   replyToID,
			})
		}
		time.Sleep(GetDelay(1200 * time.Millisecond))
	}
	return nil
}

// ─────────────────────────────────────────────
// REGISTER
// ─────────────────────────────────────────────

func init() {
	Register(ModuleInfo{
		Name:        "Porn",
		Description: "Porn Video Spam + Text+Video Raid",
		Commands: []CommandInfo{
			{Pattern: "pspam",      Handler: pspamHandler,         Sudo: true},
			{Pattern: "praid",      Handler: praidHandler,         Sudo: true},
			{Pattern: "pporn",      Handler: ppornHandler,         Sudo: true},
			{Pattern: "preplyraid", Handler: pornReplyRaidHandler, Sudo: true},
		},
	})
}
