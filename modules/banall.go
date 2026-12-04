package modules

import (
	"fmt"
	"strings"
	"time"

	"github.com/amarnathcjd/gogram/telegram"
)

/*
	PbxGo BanAll Module
	.banall  — kick all non-admin, non-bot members from the group
*/

func banallHandler(m *telegram.NewMessage) error {
	chatID := m.ChatID()
	selfID := m.SenderID()
	_, _ = m.Delete()

	progressMsg, _ := m.Client.SendMessage(chatID,
		"⏳ <b>ʙᴀɴᴀʟʟ sᴛᴀʀᴛᴇᴅ...</b>\n» ꜰᴇᴛᴄʜɪɴɢ ᴍᴇᴍʙᴇʀs...",
		&telegram.SendOptions{ParseMode: telegram.HTML},
	)

	participants, _, err := m.Client.GetChatMembers(chatID, nil)
	if err != nil {
		if progressMsg != nil {
			_, _ = progressMsg.Delete()
		}
		_, _ = m.Client.SendMessage(chatID,
			fmt.Sprintf("❌ <b>ꜰᴀɪʟᴇᴅ ᴛᴏ ꜰᴇᴛᴄʜ ᴍᴇᴍʙᴇʀs:</b> <code>%s</code>", htmlEscape(err.Error())),
			&telegram.SendOptions{ParseMode: telegram.HTML},
		)
		return nil
	}

	banned := 0
	skipped := 0
	failed := 0

	for _, p := range participants {
		if p == nil {
			continue
		}

		// Skip admins and owner via participant type string
		pType := strings.ToLower(fmt.Sprintf("%T", p.Participant))
		if strings.Contains(pType, "admin") || strings.Contains(pType, "creator") {
			skipped++
			continue
		}

		// Get user ID from participant — ChannelParticipant interface only
		var uid int64
		switch pt := p.Participant.(type) {
		case *telegram.ChannelParticipantObj:
			uid = pt.UserID
		case *telegram.ChannelParticipantSelf:
			skipped++ // self
			continue
		case *telegram.ChannelParticipantAdmin:
			skipped++
			continue
		case *telegram.ChannelParticipantBanned:
			skipped++ // already banned
			continue
		case *telegram.ChannelParticipantLeft:
			skipped++
			continue
		default:
			// fallback: try p.User field
			if p.User != nil {
				uid = p.User.ID
			} else {
				skipped++
				continue
			}
		}

		if uid == 0 || uid == selfID {
			skipped++
			continue
		}

		// Skip bots via p.User if available
		if p.User != nil && p.User.Bot {
			skipped++
			continue
		}

		_, kickErr := m.Client.KickParticipant(chatID, uid)
		if kickErr != nil {
			errText := strings.ToUpper(kickErr.Error())
			if strings.Contains(errText, "FLOOD_WAIT") {
				wait := extractFloodWait(errText)
				if wait <= 0 {
					wait = 5
				}
				time.Sleep(time.Duration(wait+1) * time.Second)
				_, kickErr = m.Client.KickParticipant(chatID, uid)
			}
			if kickErr != nil {
				failed++
				continue
			}
		}

		banned++
		time.Sleep(400 * time.Millisecond)
	}

	if progressMsg != nil {
		_, _ = progressMsg.Delete()
	}

	_, _ = m.Client.SendMessage(chatID,
		fmt.Sprintf(
			"✅ <b>ʙᴀɴᴀʟʟ ᴄᴏᴍᴘʟᴇᴛᴇ</b>\n» ʙᴀɴɴᴇᴅ: <code>%d</code>\n» sᴋɪᴘᴘᴇᴅ (ᴀᴅᴍɪɴ/ʙᴏᴛ): <code>%d</code>\n» ꜰᴀɪʟᴇᴅ: <code>%d</code>",
			banned, skipped, failed,
		),
		&telegram.SendOptions{ParseMode: telegram.HTML},
	)
	return nil
}

func init() {
	Register(ModuleInfo{
		Name:        "BanAll",
		Description: "Kick all non-admin members from the group",
		Commands: []CommandInfo{
			{Pattern: "banall", Handler: banallHandler, Sudo: true},
		},
	})
}
