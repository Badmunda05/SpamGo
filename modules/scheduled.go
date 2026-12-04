package modules

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"pbxgo/database"

	"github.com/amarnathcjd/gogram/telegram"
)

/*
	Scheduled Task Engine — IST-aware
	Tasks are stored in MongoDB and survive bot restarts.
	EnqueueScheduled(m, "20:30", fn) → runs fn at 20:30 IST today (or tomorrow if past)

	Commands:
	.schedlist         — list pending scheduled tasks
	.schedcancel <id>  — cancel a scheduled task by ID
*/

// ─────────────────────────────────────────────
// IST location
// ─────────────────────────────────────────────

var istLoc *time.Location

func init() {
	var err error
	istLoc, err = time.LoadLocation("Asia/Kolkata")
	if err != nil {
		istLoc = time.FixedZone("IST", 5*3600+30*60)
	}
}

// ─────────────────────────────────────────────
// In-memory task map (re-hydrated from DB on start)
// ─────────────────────────────────────────────

type scheduledTask struct {
	ID       string
	ChatID   int64
	RunAt    time.Time
	Label    string
	fn       func()
}

var (
	tasksMu sync.Mutex
	tasks   = make(map[string]*scheduledTask)
)

// nextIST returns the next occurrence of HH:MM in IST (today or tomorrow)
func nextIST(hhMM string) (time.Time, error) {
	parts := strings.Split(hhMM, ":")
	if len(parts) != 2 {
		return time.Time{}, fmt.Errorf("invalid time %q", hhMM)
	}
	var h, min int
	if _, err := fmt.Sscanf(parts[0], "%d", &h); err != nil {
		return time.Time{}, err
	}
	if _, err := fmt.Sscanf(parts[1], "%d", &min); err != nil {
		return time.Time{}, err
	}

	now := time.Now().In(istLoc)
	t := time.Date(now.Year(), now.Month(), now.Day(), h, min, 0, 0, istLoc)
	if t.Before(now) {
		t = t.Add(24 * time.Hour)
	}
	return t, nil
}

// EnqueueScheduled queues fn to run at HH:MM IST; saves to DB
func EnqueueScheduled(m *telegram.NewMessage, hhMM string, fn func()) {
	runAt, err := nextIST(hhMM)
	if err != nil {
		Reply(m, fmt.Sprintf("❌ ɪɴᴠᴀʟɪᴅ ᴛɪᴍᴇ: <code>%s</code>", hhMM))
		return
	}

	id := fmt.Sprintf("%d_%s_%d", m.ChatID(), hhMM, time.Now().UnixNano())
	task := &scheduledTask{
		ID:     id,
		ChatID: m.ChatID(),
		RunAt:  runAt,
		Label:  fmt.Sprintf("chat=%d time=%s", m.ChatID(), hhMM),
		fn:     fn,
	}

	tasksMu.Lock()
	tasks[id] = task
	tasksMu.Unlock()

	// Persist to DB
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	database.SaveScheduledTask(ctx, id, m.ChatID(), runAt, hhMM)

	go func() {
		wait := time.Until(runAt)
		if wait > 0 {
			time.Sleep(wait)
		}
		tasksMu.Lock()
		_, still := tasks[id]
		tasksMu.Unlock()
		if !still {
			return // cancelled
		}
		fn()
		tasksMu.Lock()
		delete(tasks, id)
		tasksMu.Unlock()
		ctx2, cancel2 := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel2()
		database.DeleteScheduledTask(ctx2, id)
	}()
}

// ─────────────────────────────────────────────
// .schedlist — show pending tasks
// ─────────────────────────────────────────────

func schedListHandler(m *telegram.NewMessage) error {
	_, _ = m.Delete()
	tasksMu.Lock()
	defer tasksMu.Unlock()

	if len(tasks) == 0 {
		Reply(m, "ℹ️ ɴᴏ ᴘᴇɴᴅɪɴɢ sᴄʜᴇᴅᴜʟᴇᴅ ᴛᴀsᴋs.")
		return nil
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("<b>⏰ ᴘᴇɴᴅɪɴɢ ᴛᴀsᴋs (%d):</b>\n\n", len(tasks)))
	i := 1
	for id, t := range tasks {
		ist := t.RunAt.In(istLoc)
		sb.WriteString(fmt.Sprintf(
			"<code>%d.</code> <b>%s</b>\n    ▸ ʀᴜɴ ᴀᴛ: <code>%s</code>\n    ▸ ɪᴅ: <code>%s</code>\n\n",
			i, t.Label, ist.Format("15:04 IST"), id[:12],
		))
		i++
	}
	Reply(m, sb.String())
	return nil
}

// ─────────────────────────────────────────────
// .schedcancel <id_prefix> — cancel a task
// ─────────────────────────────────────────────

func schedCancelHandler(m *telegram.NewMessage) error {
	prefix := strings.TrimSpace(GetArgs(m))
	if prefix == "" {
		Reply(m, "⚠️ <b>ᴜsᴀɢᴇ:</b> <code>.schedcancel &lt;id_prefix&gt;</code>")
		return nil
	}

	_, _ = m.Delete()
	tasksMu.Lock()
	var found string
	for id := range tasks {
		if strings.HasPrefix(id, prefix) {
			found = id
			break
		}
	}
	if found != "" {
		delete(tasks, found)
	}
	tasksMu.Unlock()

	if found == "" {
		Reply(m, fmt.Sprintf("❌ ɴᴏ ᴛᴀsᴋ ꜰᴏᴜɴᴅ ᴡɪᴛʜ ᴘʀᴇꜰɪx <code>%s</code>", htmlEscape(prefix)))
		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	database.DeleteScheduledTask(ctx, found)

	Reply(m, fmt.Sprintf("✅ <b>ᴛᴀsᴋ ᴄᴀɴᴄᴇʟʟᴇᴅ:</b> <code>%s</code>", found[:12]))
	return nil
}

// ─────────────────────────────────────────────
// REGISTER
// ─────────────────────────────────────────────

func init() {
	Register(ModuleInfo{
		Name:        "Scheduled",
		Description: "Scheduled command engine (IST time-based)",
		Commands: []CommandInfo{
			{Pattern: "schedlist",   Handler: schedListHandler,   Sudo: true},
			{Pattern: "schedcancel", Handler: schedCancelHandler, Sudo: true},
		},
	})
}
