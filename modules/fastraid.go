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
	Fast Raid Module — minimal delay (100ms) variants
	fspam   <text> <count>    — fast spam
	fraid   <count>           — fast hindi raid
	fpraid  <count>           — fast punjabi raid
	fhraid  <count>           — fast hindi devnagari raid
	feraid  <count>           — fast english porn raid
	ffraid  <count>           — fast porn video raid (no text)
	fmraid  <count> [uid]     — fast mention raid (punjabi)

	Remote: append chatID as last arg
	Scheduled: append HH:MM (24h IST) as last arg
	  e.g. .fspam Hello 10 20:30  → runs at 8:30 PM IST
	  e.g. .fraid 20 -1001234567 20:30
*/

const fastDelay = 100 * time.Millisecond

// ─────────────────────────────────────────────
// parseFastArgs — parses: text count [chatID] [HH:MM]
// for text commands
// returns: text, count, chatID, schedTime("" = now)
// ─────────────────────────────────────────────

func parseFastArgs(m *telegram.NewMessage) (text string, count int, chatID int64, schedTime string) {
	raw := strings.TrimSpace(GetArgs(m))
	parts := strings.Fields(raw)
	chatID = m.ChatID()

	if len(parts) == 0 {
		return
	}

	// Detect trailing HH:MM
	last := parts[len(parts)-1]
	if isTimeArg(last) {
		schedTime = last
		parts = parts[:len(parts)-1]
	}

	// Detect trailing chatID (negative number)
	if len(parts) > 0 {
		last = parts[len(parts)-1]
		var cid int64
		if _, err := fmt.Sscanf(last, "%d", &cid); err == nil && cid < 0 {
			chatID = cid
			parts = parts[:len(parts)-1]
		}
	}

	// Last remaining part is count (if numeric), rest is text
	if len(parts) == 0 {
		count = 1
		return
	}

	// Find count — last numeric arg
	var cnt int
	if _, err := fmt.Sscanf(parts[len(parts)-1], "%d", &cnt); err == nil && cnt > 0 {
		count = cnt
		text = strings.Join(parts[:len(parts)-1], " ")
	} else {
		count = 1
		text = strings.Join(parts, " ")
	}
	return
}

// parseFastCountArgs — for raid commands: count [chatID] [HH:MM]
func parseFastCountArgs(m *telegram.NewMessage) (count int, chatID int64, schedTime string) {
	raw := strings.TrimSpace(GetArgs(m))
	parts := strings.Fields(raw)
	chatID = m.ChatID()
	count = 10

	if len(parts) == 0 {
		return
	}

	last := parts[len(parts)-1]
	if isTimeArg(last) {
		schedTime = last
		parts = parts[:len(parts)-1]
	}
	if len(parts) > 0 {
		last = parts[len(parts)-1]
		var cid int64
		if _, err := fmt.Sscanf(last, "%d", &cid); err == nil && cid < 0 {
			chatID = cid
			parts = parts[:len(parts)-1]
		}
	}
	if len(parts) > 0 {
		fmt.Sscanf(parts[0], "%d", &count)
	}
	return
}

func isTimeArg(s string) bool {
	if len(s) < 4 || len(s) > 5 {
		return false
	}
	parts := strings.Split(s, ":")
	if len(parts) != 2 {
		return false
	}
	var h, min int
	if _, err := fmt.Sscanf(parts[0], "%d", &h); err != nil {
		return false
	}
	if _, err := fmt.Sscanf(parts[1], "%d", &min); err != nil {
		return false
	}
	return h >= 0 && h <= 23 && min >= 0 && min <= 59
}

// ─────────────────────────────────────────────
// scheduledOrNow — if schedTime set, enqueue; else run inline
// ─────────────────────────────────────────────

func scheduledOrNow(m *telegram.NewMessage, schedTime string, fn func()) {
	if schedTime == "" {
		go fn()
		return
	}
	EnqueueScheduled(m, schedTime, fn)
	Reply(m, fmt.Sprintf(
		"⏰ <b>sᴄʜᴇᴅᴜʟᴇᴅ ꜰᴏʀ %s ɪsᴛ</b>", schedTime,
	))
}

// ─────────────────────────────────────────────
// .fspam <text> <count> [chatID] [HH:MM]
// ─────────────────────────────────────────────

func fspamHandler(m *telegram.NewMessage) error {
	text, count, chatID, sched := parseFastArgs(m)
	if text == "" || count < 1 {
		Reply(m, "⚠️ <b>ᴜsᴀɢᴇ:</b> <code>.fspam Hello 20</code>\n<code>.fspam Hello 20 20:30</code>\n<code>.fspam Hello 20 -100123456 20:30</code>")
		return nil
	}
	_, _ = m.Delete()

	scheduledOrNow(m, sched, func() {
		setSpamActive(chatID)
		defer setSpamStopped(chatID)
		for i := 0; i < count; i++ {
			if !isSpamActive(chatID) {
				break
			}
			_, err := m.Client.SendMessage(chatID, text, &telegram.SendOptions{ParseMode: telegram.HTML})
			if err != nil {
				if handleFlood(err) {
					i--
					continue
				}
			}
			time.Sleep(fastDelay)
		}
	})
	return nil
}

// ─────────────────────────────────────────────
// .fraid <count> [chatID] [HH:MM] — fast hindi raid
// ─────────────────────────────────────────────

func fraidHandler(m *telegram.NewMessage) error {
	count, chatID, sched := parseFastCountArgs(m)
	_, _ = m.Delete()

	scheduledOrNow(m, sched, func() {
		rng := rand.New(rand.NewSource(time.Now().UnixNano()))
		setRaidActive(chatID)
		defer setRaidStopped(chatID)
		for i := 0; i < count; i++ {
			if !isRaidActive(chatID) {
				break
			}
			text := config.RAID[rng.Intn(len(config.RAID))]
			_, err := m.Client.SendMessage(chatID, text, &telegram.SendOptions{ParseMode: telegram.HTML})
			if err != nil && handleFlood(err) {
				i--
				continue
			}
			time.Sleep(fastDelay)
		}
	})
	return nil
}

// ─────────────────────────────────────────────
// .fpraid <count> [chatID] [HH:MM] — fast punjabi raid
// ─────────────────────────────────────────────

func fpraidHandler(m *telegram.NewMessage) error {
	count, chatID, sched := parseFastCountArgs(m)
	_, _ = m.Delete()

	scheduledOrNow(m, sched, func() {
		rng := rand.New(rand.NewSource(time.Now().UnixNano()))
		setRaidActive(chatID)
		defer setRaidStopped(chatID)
		for i := 0; i < count; i++ {
			if !isRaidActive(chatID) {
				break
			}
			text := config.PUNRAID[rng.Intn(len(config.PUNRAID))]
			_, err := m.Client.SendMessage(chatID, text, &telegram.SendOptions{ParseMode: telegram.HTML})
			if err != nil && handleFlood(err) {
				i--
				continue
			}
			time.Sleep(fastDelay)
		}
	})
	return nil
}

// ─────────────────────────────────────────────
// .fhraid — fast hindi devnagari raid
// ─────────────────────────────────────────────

func fhraidHandler(m *telegram.NewMessage) error {
	count, chatID, sched := parseFastCountArgs(m)
	_, _ = m.Delete()

	scheduledOrNow(m, sched, func() {
		rng := rand.New(rand.NewSource(time.Now().UnixNano()))
		setRaidActive(chatID)
		defer setRaidStopped(chatID)
		for i := 0; i < count; i++ {
			if !isRaidActive(chatID) {
				break
			}
			text := config.HIRAID[rng.Intn(len(config.HIRAID))]
			_, err := m.Client.SendMessage(chatID, text, &telegram.SendOptions{ParseMode: telegram.HTML})
			if err != nil && handleFlood(err) {
				i--
				continue
			}
			time.Sleep(fastDelay)
		}
	})
	return nil
}

// ─────────────────────────────────────────────
// .ffraid — fast porn video raid (no text)
// ─────────────────────────────────────────────

func ffraidHandler(m *telegram.NewMessage) error {
	count, chatID, sched := parseFastCountArgs(m)
	_, _ = m.Delete()

	scheduledOrNow(m, sched, func() {
		rng := rand.New(rand.NewSource(time.Now().UnixNano()))
		setRaidActive(chatID)
		defer setRaidStopped(chatID)
		for i := 0; i < count; i++ {
			if !isRaidActive(chatID) {
				break
			}
			video := config.PORNVIDEOS[rng.Intn(len(config.PORNVIDEOS))]
			_, err := m.Client.SendMedia(chatID, video, &telegram.MediaOptions{})
			if err != nil {
				if handleFlood(err) {
					i--
					continue
				}
			}
			time.Sleep(300 * time.Millisecond)
		}
	})
	return nil
}

// ─────────────────────────────────────────────
// .fmraid <count> [uid] — fast mention raid (Punjabi)
// ─────────────────────────────────────────────

func fmraidHandler(m *telegram.NewMessage) error {
	target, count, err := resolveMentionTarget(m)
	if err != nil {
		Reply(m, "⚠️ <b>ᴜsᴀɢᴇ:</b> <code>.fmraid 20</code> (reply) ᴏʀ <code>.fmraid 20 123456</code>")
		return nil
	}
	_, _ = m.Delete()

	go func() {
		rng := rand.New(rand.NewSource(time.Now().UnixNano()))
		setRaidActive(m.ChatID())
		defer setRaidStopped(m.ChatID())
		for i := 0; i < count; i++ {
			if !isRaidActive(m.ChatID()) {
				break
			}
			line := config.PUNRAID[rng.Intn(len(config.PUNRAID))]
			text := fmt.Sprintf(`<a href="tg://user?id=%d">%s</a> %s`,
				target.id, htmlEscape(target.firstName), line)
			_, err := m.Client.SendMessage(m.ChatID(), text, &telegram.SendOptions{ParseMode: telegram.HTML})
			if err != nil && handleFlood(err) {
				i--
				continue
			}
			time.Sleep(fastDelay)
		}
	}()
	return nil
}

// ─────────────────────────────────────────────
// REGISTER
// ─────────────────────────────────────────────

func init() {
	Register(ModuleInfo{
		Name:        "FastRaid",
		Description: "Fast variants of all raids (100ms delay) + scheduled support",
		Commands: []CommandInfo{
			{Pattern: "fspam",  Handler: fspamHandler,  Sudo: true},
			{Pattern: "fraid",  Handler: fraidHandler,  Sudo: true},
			{Pattern: "fpraid", Handler: fpraidHandler, Sudo: true},
			{Pattern: "fhraid", Handler: fhraidHandler, Sudo: true},
			{Pattern: "ffraid", Handler: ffraidHandler, Sudo: true},
			{Pattern: "fmraid", Handler: fmraidHandler, Sudo: true},
		},
	})
}
