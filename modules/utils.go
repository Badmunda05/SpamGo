package modules

import (
	"fmt"
	"strings"
	"time"

	"github.com/amarnathcjd/gogram/telegram"
)

var IsBotMode bool

// Reply sends a reply with flood wait handling (max 3 retries)
func Reply(m *telegram.NewMessage, text string) (*telegram.NewMessage, error) {
	retries := 0
	for retries < 3 {
		msg, err := m.Reply(text, &telegram.SendOptions{
			ParseMode: telegram.HTML,
		})
		if err != nil {
			errText := strings.ToUpper(err.Error())
			if strings.Contains(errText, "FLOOD_WAIT") {
				wait := extractFloodWait(errText)
				if wait <= 0 {
					wait = 5
				}
				time.Sleep(time.Duration(wait+1) * time.Second)
				retries++
				continue
			}
			// Reply failed — fallback to SendMessage
			_, _ = m.Client.SendMessage(m.ChatID(), text, &telegram.SendOptions{
				ParseMode: telegram.HTML,
			})
			return nil, err
		}
		return msg, nil
	}
	return nil, fmt.Errorf("reply failed after retries")
}

// GetArgs returns everything after the first word/command
func GetArgs(m *telegram.NewMessage) string {
	text := m.Text()
	if idx := findSpace(text); idx != -1 {
		return text[idx+1:]
	}
	return ""
}

func findSpace(s string) int {
	for i, c := range s {
		if c == ' ' {
			return i
		}
	}
	return -1
}

// extractFloodWait parses the wait seconds from a FLOOD_WAIT error string
func extractFloodWait(errText string) int {
	var wait int
	_, _ = fmt.Sscanf(errText, "FLOOD_WAIT_%d", &wait)
	return wait
}

// ─────────────────────────────────────────────
// Mention helpers — used by all raid/spam commands
// ─────────────────────────────────────────────

// MentionTarget holds the reply target's ID and display name.
type MentionTarget struct {
	ID   int64
	Name string
}

// GetReplyTarget extracts sender ID + name from the replied-to message.
// Returns nil if m is not a reply or the message cannot be fetched.
func GetReplyTarget(m *telegram.NewMessage) (*MentionTarget, int32) {
	if !m.IsReply() {
		return nil, 0
	}
	r, err := m.GetReplyMessage()
	if err != nil || r == nil {
		return nil, 0
	}
	uid := r.SenderID()
	name := fmt.Sprintf("%d", uid)
	if s := r.Sender; s != nil && s.FirstName != "" {
		name = s.FirstName
	}
	return &MentionTarget{ID: uid, Name: name}, int32(r.ID)
}

// MentionPrefix returns the HTML mention tag for a target.
// Returns "" if target is nil (no reply).
func MentionPrefix(t *MentionTarget) string {
	if t == nil {
		return ""
	}
	escaped := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(t.Name)
	return fmt.Sprintf(`<a href="tg://user?id=%d">%s</a> `, t.ID, escaped)
}

// WithMention prepends a mention to text if target is not nil.
func WithMention(t *MentionTarget, text string) string {
	return MentionPrefix(t) + text
}

// ─────────────────────────────────────────────
// parseRemoteArgs — parses "count [chatID]" from command args
// Returns count and chatID (defaults to m.ChatID() if no remote ID given)
// ─────────────────────────────────────────────
func parseRemoteArgs(m *telegram.NewMessage) (count int, chatID int64) {
	chatID = m.ChatID()
	parts := strings.Fields(GetArgs(m))

	if len(parts) == 0 {
		count = 1
		return
	}

	// Last arg: check if it's a negative chatID (group)
	last := parts[len(parts)-1]
	var cid int64
	if _, err := fmt.Sscanf(last, "%d", &cid); err == nil && cid < 0 {
		chatID = cid
		parts = parts[:len(parts)-1]
	}

	// First remaining arg is count
	if len(parts) > 0 {
		fmt.Sscanf(parts[0], "%d", &count)
	}
	if count < 1 {
		count = 1
	}
	return
}
