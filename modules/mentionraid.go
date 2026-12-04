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
	PbxGo Mention Raid Module
	Ported from PBX_SPAM_USERBOT
	.pbiraid <count> [reply|uid]  — Punjabi "Baari Barsi" mention raid
	.hiraid  <count> [reply|uid]  — Hindi devnagari mention raid
	.oneword <count> [reply|uid]  — One-word-per-message mention raid
	.imoji   <count> [reply|uid]  — Emoji mention raid

	Each message: <a href="tg://user?id=X">Name</a> <string>
	Resolve target: reply to their message, or pass numeric user ID as 2nd arg.
*/

// ─────────────────────────────────────────────
// mentionTarget
// ─────────────────────────────────────────────

type mentionTarget struct {
	id        int64
	firstName string
}

// resolveMentionTarget returns target from reply or numeric arg.
// args format: "<count>" (reply required) or "<count> <user_id>"
func resolveMentionTarget(m *telegram.NewMessage) (*mentionTarget, int, error) {
	args := strings.TrimSpace(GetArgs(m))
	parts := strings.Fields(args)

	if len(parts) == 0 {
		return nil, 0, fmt.Errorf("no args")
	}

	var count int
	fmt.Sscanf(parts[0], "%d", &count)
	if count < 1 {
		return nil, 0, fmt.Errorf("count must be >= 1")
	}

	// Two args: count + user_id (numeric only)
	if len(parts) >= 2 {
		var uid int64
		if _, err := fmt.Sscanf(parts[1], "%d", &uid); err == nil && uid != 0 {
			return &mentionTarget{
				id:        uid,
				firstName: fmt.Sprintf("%d", uid),
			}, count, nil
		}
		return nil, 0, fmt.Errorf("second arg must be a numeric user ID")
	}

	// One arg + reply
	if !m.IsReply() {
		return nil, 0, fmt.Errorf("reply to target or pass user ID")
	}
	replyMsg, err := m.GetReplyMessage()
	if err != nil || replyMsg == nil {
		return nil, 0, fmt.Errorf("failed to get replied message")
	}

	uid := replyMsg.SenderID()
	name := fmt.Sprintf("%d", uid)
	if s := replyMsg.Sender; s != nil {
		if s.FirstName != "" {
			name = s.FirstName
		}
	}
	return &mentionTarget{id: uid, firstName: name}, count, nil
}

// ─────────────────────────────────────────────
// mentionRaidLoop — core loop, shared by all mention raid commands
// ─────────────────────────────────────────────

func mentionRaidLoop(
	m *telegram.NewMessage,
	list []string,
	target *mentionTarget,
	count int,
	delay time.Duration,
) error {
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	_, _ = m.Delete()
	setSpamActive(m.ChatID())
	defer setSpamStopped(m.ChatID())

	for i := 0; i < count; i++ {
		if !isSpamActive(m.ChatID()) {
			break
		}
		line := list[rng.Intn(len(list))]
		text := fmt.Sprintf(
			`<a href="tg://user?id=%d">%s</a> %s`,
			target.id, htmlEscape(target.firstName), line,
		)
		_, err := m.Client.SendMessage(m.ChatID(), text, &telegram.SendOptions{
			ParseMode: telegram.HTML,
		})
		if err != nil {
			if handleFlood(err) {
				i--
				continue
			}
			time.Sleep(2 * time.Second)
			continue
		}
		time.Sleep(delay)
	}
	return nil
}

func htmlEscape(s string) string {
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	return s
}

// ─────────────────────────────────────────────
// Command handlers
// ─────────────────────────────────────────────

const mentionUsage = "⚠️ <b>ᴜsᴀɢᴇ:</b>\n• <code>.%s 10</code> (reply to target)\n• <code>.%s 10 123456789</code> (user ID)"

func pbiraidHandler(m *telegram.NewMessage) error {
	t, n, err := resolveMentionTarget(m)
	if err != nil {
		Reply(m, fmt.Sprintf(mentionUsage, "pbiraid", "pbiraid"))
		return nil
	}
	return mentionRaidLoop(m, config.PBIRAID, t, n, 700*time.Millisecond)
}

func hiraidHandler(m *telegram.NewMessage) error {
	t, n, err := resolveMentionTarget(m)
	if err != nil {
		Reply(m, fmt.Sprintf(mentionUsage, "hiraid", "hiraid"))
		return nil
	}
	return mentionRaidLoop(m, config.HIRAID, t, n, 700*time.Millisecond)
}

func onewordHandler(m *telegram.NewMessage) error {
	t, n, err := resolveMentionTarget(m)
	if err != nil {
		Reply(m, fmt.Sprintf(mentionUsage, "oneword", "oneword"))
		return nil
	}
	return mentionRaidLoop(m, config.ONEWORD, t, n, 500*time.Millisecond)
}

func imojiHandler(m *telegram.NewMessage) error {
	t, n, err := resolveMentionTarget(m)
	if err != nil {
		Reply(m, fmt.Sprintf(mentionUsage, "imoji", "imoji"))
		return nil
	}
	return mentionRaidLoop(m, config.EMOJI, t, n, 500*time.Millisecond)
}

// ─────────────────────────────────────────────
// REGISTER
// ─────────────────────────────────────────────

func init() {
	Register(ModuleInfo{
		Name:        "MentionRaid",
		Description: "Mention-tag raid commands from PBX",
		Commands: []CommandInfo{
			{Pattern: "pbiraid", Handler: pbiraidHandler, Sudo: true},
			{Pattern: "hiraid",  Handler: hiraidHandler,  Sudo: true},
			{Pattern: "oneword", Handler: onewordHandler, Sudo: true},
			{Pattern: "imoji",   Handler: imojiHandler,   Sudo: true},
		},
	})
}
