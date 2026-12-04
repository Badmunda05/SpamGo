package modules

import (
	"fmt"
	"strings"

	"github.com/amarnathcjd/gogram/telegram"
)

/*
	Help Menu — paginated InlineKeyboard
	API confirmed from basic.go:
	  Rows: []*telegram.KeyboardButtonRow (pointer slice)
	  {Buttons: []telegram.KeyboardButton{...}} (value struct, pointer via &)
	  telegram.Button.Data(label, data)
	  c.DataString() → string
	  c.Edit(text, opts) → (*NewMessage, error) — discard both
	  c.Answer(text)
*/

type helpSection struct {
	Emoji   string
	Title   string
	Content string
}

var helpSections = map[string]helpSection{
	"spam": {Emoji: "💬", Title: "Spam",
		Content: `<b>💬 SPAM COMMANDS</b>

<code>.spam &lt;text&gt; &lt;count&gt;</code>
<code>.sspam &lt;text&gt; &lt;count&gt;</code> — silent
<code>.stopspam</code> — stop
<code>.ds &lt;text&gt;</code> — delete + spam once
<code>.hang</code> — hang chat
<b>⚡ Fast:</b> <code>.fspam &lt;text&gt; &lt;n&gt; [chatID] [HH:MM]</code>
<b>🌐 Remote:</b> <code>.rspam &lt;text&gt; &lt;n&gt; &lt;chatID&gt;</code>`},

	"raid": {Emoji: "⚔️", Title: "Raid",
		Content: `<b>⚔️ RAID COMMANDS</b>

<code>.raid / .hraid / .eraid / .punraid &lt;count&gt;</code>
<code>.stopraid</code> / <code>.stopraidall</code>
<b>⚡ Fast:</b> <code>.fraid / .fpraid / .fhraid &lt;n&gt; [chatID] [HH:MM]</code>
<code>.fmraid &lt;count&gt; [uid]</code>
<b>🌐 Remote:</b> <code>.rraid / .rpraid &lt;count&gt; &lt;chatID&gt;</code>
<code>.stopremote &lt;chatID&gt;</code>`},

	"mention": {Emoji: "📌", Title: "Mention",
		Content: `<b>📌 MENTION RAID</b>
Reply to target OR pass numeric ID as 2nd arg.

<code>.pbiraid &lt;n&gt; [uid]</code> — Punjabi Baari Barsi
<code>.hiraid  &lt;n&gt; [uid]</code> — Hindi devnagari
<code>.oneword &lt;n&gt; [uid]</code> — one word per msg
<code>.imoji   &lt;n&gt; [uid]</code> — random emoji`},

	"replyraid": {Emoji: "↩️", Title: "Reply Raid",
		Content: `<b>↩️ REPLY RAID</b>
Reply to target's message first.

<code>.replyraid</code>    — Hindi gali
<code>.hreplyraid</code>   — Hindi strings
<code>.ereplyraid</code>   — English
<code>.punreplyraid</code> — Punjabi text
<code>.preplyraid</code>   — Porn + text
<code>.pprraid / .hprraid / .eprraid</code> — Punjabi/Hindi/Eng + Porn
<code>.creplyraid</code>   — Custom list
<code>.cpreplyraid</code>  — Custom + Porn

<b>🛑 Stop:</b>
<code>.stopreplyraid / .stoprr</code>
<code>.stoppreplyraid / .stopprr</code>
<code>.stopppr / .stophpr / .stopepr</code>
<code>.stopcreplyraid / .stopcpreplyraid</code>
<code>.stopraid</code> — stop ALL`},

	"porn": {Emoji: "🔞", Title: "Porn Raid",
		Content: `<b>🔞 PORN RAID</b>

<code>.praid &lt;n&gt;</code>  — porn + English text
<code>.pporn / .ppraid &lt;n&gt;</code> — Punjabi + porn
<code>.hporn / .hpraid &lt;n&gt;</code> — Hindi + porn
<code>.eporn / .epraid &lt;n&gt;</code> — English + porn
<code>.ffraid &lt;n&gt; [chatID]</code> — fast porn (no text)
<b>Reply watchers:</b>
<code>.preplyraid / .pprraid / .hprraid / .eprraid</code>
<code>.cpreplyraid</code> — custom + porn reply`},

	"custom": {Emoji: "📝", Title: "Custom Lists",
		Content: `<b>📝 CUSTOM RAID LISTS</b>

<b>Add:</b> <code>.cadd / .cpadd / .crradd / .cprradd &lt;text&gt;</code>
<b>List:</b> <code>.clist / .cplist / .crrlist / .cprrlist</code>
<b>Remove:</b> <code>.cremove / .cpremove / .crrremove / .cprrremove &lt;n&gt;</code>
<b>Use:</b>
<code>.craid / .cpraid &lt;count&gt;</code>
<code>.creplyraid / .cpreplyraid</code>`},

	"galispam": {Emoji: "🔄", Title: "Gali Spam",
		Content: `<b>🔄 GALI SPAM</b>

<code>.galispam</code>     — continuous gali loop
<code>.stopgalispam</code> — stop it`},

	"purge": {Emoji: "🧹", Title: "Purge",
		Content: `<b>🧹 PURGE / MOD COMMANDS</b>

<code>.ppurge</code>              — delete reply→current range
<code>.ppurgeme &lt;count&gt;</code>    — delete last N of your msgs
<code>.ppurgeuser [count]</code>  — delete target's msgs (reply)
<code>.ddel</code>                — delete replied message
<code>.sd &lt;sec&gt; &lt;text&gt;</code>       — self-destruct message
<code>.banall</code>              — kick all non-admin members`},

	"misc": {Emoji: "🌸", Title: "Misc",
		Content: `<b>🌸 MISC COMMANDS</b>

<b>Shayari:</b> <code>.shayari / .pshayari / .hshayari / .eshayari / .ashayari [n]</code>
<b>Birthday:</b> <code>.bday / .pbday / .hbday / .ebday / .abday [name]</code>
<b>Flirt:</b> <code>.flirt / .hflirt / .eflirt [n] [chatID]</code>
<b>Roast:</b> <code>.roast [n] [chatID]</code>`},

	"afk": {Emoji: "😴", Title: "AFK",
		Content: `<b>😴 AFK COMMANDS</b>

<code>.afk [reason]</code> — go AFK with optional reason
<code>.unafk</code>        — return manually
↳ Auto-clears when you send any message.
↳ Notifies anyone who mentions/replies (once).`},

	"utils": {Emoji: "🛠", Title: "Utils",
		Content: `<b>🛠 UTILS</b>

<code>.b64e / .base64enc &lt;text&gt;</code> — Base64 encode
<code>.b64d / .base64dec &lt;text&gt;</code> — Base64 decode
<code>.calc &lt;expr&gt;</code>  — math: + - * / ** % sqrt sin cos tan
<code>.react</code>  — react with random emoji
<code>.schedlist / .schedcancel &lt;id&gt;</code>`},

	"speed": {Emoji: "⚡", Title: "Speed",
		Content: `<b>⚡ SPEED CONTROL</b>

<code>.setspeed 1</code>  → 1× ɴᴏʀᴍᴀʟ
<code>.setspeed 2</code>  → 2× ꜰᴀsᴛᴇʀ
<code>.setspeed 4</code>  → 4× ꜰᴀsᴛᴇʀ
<code>.setspeed 8</code>  → 8× ꜰᴀsᴛᴇʀ
<code>.setspeed 10</code> → 10× ᴍᴀx
<code>.setspeed 0</code>  → ʀᴇsᴇᴛ ɴᴏʀᴍᴀʟ
<code>.setspeed -1</code> → sʟᴏᴡᴇʀ
<code>.speed</code>       → ᴄᴜʀʀᴇɴᴛ ᴍᴜʟᴛɪᴘʟɪᴇʀ
↳ ᴘᴇʀsɪsᴛᴇᴅ ᴛᴏ ᴅʙ — sᴜʀᴠɪᴠᴇs ʀᴇsᴛᴀʀᴛs`},

	"schedule": {Emoji: "⏰", Title: "Schedule",
		Content: `<b>⏰ SCHEDULED RAIDS (IST)</b>

Append <code>HH:MM</code> as last arg to any fast cmd:
<code>.fspam Hello 20 20:30</code>
<code>.fraid 50 21:00</code>
<code>.fpraid 30 -100123456 22:00</code>
↳ IST time. If past today → runs tomorrow.
↳ Survives restart (stored in MongoDB).
<code>.schedlist / .schedcancel &lt;prefix&gt;</code>`},
}

var sectionOrder = []string{
	"spam", "raid", "mention", "replyraid",
	"porn", "custom", "galispam", "purge",
	"misc", "afk", "utils", "speed", "schedule",
}

const mainMenuText = `<b>🤖 SpamGo v2 — Help Menu</b>

ᴄʜᴏᴏsᴇ ᴀ sᴇᴄᴛɪᴏɴ:
<i>Tip: .help &lt;section&gt; for direct access</i>`

// ─────────────────────────────────────────────
// Keyboard builders
// CONFIRMED: Rows is []*KeyboardButtonRow (pointer slice)
// ─────────────────────────────────────────────

func buildMainKeyboard() *telegram.ReplyInlineMarkup {
	rows := make([]*telegram.KeyboardButtonRow, 0)
	var pair []telegram.KeyboardButton

	for i, key := range sectionOrder {
		sec := helpSections[key]
		label := fmt.Sprintf("%s %s", sec.Emoji, sec.Title)
		pair = append(pair, telegram.Button.Data(label, "help_"+key))

		if len(pair) == 2 || i == len(sectionOrder)-1 {
			row := &telegram.KeyboardButtonRow{Buttons: pair}
			rows = append(rows, row)
			pair = nil
		}
	}
	return &telegram.ReplyInlineMarkup{Rows: rows}
}

func buildBackKeyboard() *telegram.ReplyInlineMarkup {
	return &telegram.ReplyInlineMarkup{
		Rows: []*telegram.KeyboardButtonRow{
			{Buttons: []telegram.KeyboardButton{
				telegram.Button.Data("« ʙᴀᴄᴋ", "help_main"),
			}},
		},
	}
}

// ─────────────────────────────────────────────
// .help [section]
// ─────────────────────────────────────────────

func helpHandler(m *telegram.NewMessage) error {
	_, _ = m.Delete()

	arg := strings.ToLower(strings.TrimSpace(GetArgs(m)))
	if arg != "" {
		if sec, ok := helpSections[arg]; ok {
			Reply(m, sec.Content)
			return nil
		}
		Reply(m, fmt.Sprintf(
			"❌ ᴜɴᴋɴᴏᴡɴ: <code>%s</code>\nᴀᴠᴀɪʟᴀʙʟᴇ: <code>%s</code>",
			htmlEscape(arg),
			strings.Join(sectionOrder, " | "),
		))
		return nil
	}

	_, _ = m.Client.SendMessage(m.ChatID(), mainMenuText, &telegram.SendOptions{
		ParseMode:   telegram.HTML,
		ReplyMarkup: buildMainKeyboard(),
	})
	return nil
}

// ─────────────────────────────────────────────
// HandleHelpCallback — prefix router for "help_*"
// ─────────────────────────────────────────────

func HandleHelpCallback(c *telegram.CallbackQuery) error {
	data := c.DataString()

	if data == "help_main" {
		_, _ = c.Edit(mainMenuText, &telegram.SendOptions{
			ParseMode:   telegram.HTML,
			ReplyMarkup: buildMainKeyboard(),
		})
		c.Answer("")
		return nil
	}

	if strings.HasPrefix(data, "help_") {
		key := strings.TrimPrefix(data, "help_")
		if sec, ok := helpSections[key]; ok {
			_, _ = c.Edit(sec.Content, &telegram.SendOptions{
				ParseMode:   telegram.HTML,
				ReplyMarkup: buildBackKeyboard(),
			})
			c.Answer("")
			return nil
		}
	}

	c.Answer("❓ ᴜɴᴋɴᴏᴡɴ")
	return nil
}

// ─────────────────────────────────────────────
// REGISTER
// ─────────────────────────────────────────────

func init() {
	Register(ModuleInfo{
		Name:        "HelpMenu",
		Description: "Paginated inline keyboard help",
		Commands: []CommandInfo{
			{Pattern: "help", Handler: helpHandler, Sudo: false},
		},
	})
}
