package modules

import (
	"encoding/base64"
	"fmt"
	"math"
	"math/rand"
	"strconv"
	"strings"
	"time"

	"pbxgo/config"

	"github.com/amarnathcjd/gogram/telegram"
)

/*
	PbxGo Utils Extra Module
	Ported from PBX_SPAM_USERBOT
	.base64enc / .b64e   — Base64 encode text or replied text
	.base64dec / .b64d   — Base64 decode text or replied text
	.calc  / .calculate  — Evaluate math expression
	.react               — React to replied message with random emoji from EMOJI list
*/

// ─────────────────────────────────────────────
// .base64enc / .b64e
// ─────────────────────────────────────────────

func base64encHandler(m *telegram.NewMessage) error {
	text := argsOrReplyText(m)
	if text == "" {
		Reply(m, "⚠️ <b>ᴜsᴀɢᴇ:</b> <code>.b64e Hello World</code>")
		return nil
	}
	encoded := base64.StdEncoding.EncodeToString([]byte(text))
	_, _ = m.Delete()
	Reply(m, fmt.Sprintf(
		"🔐 <b>ʙᴀsᴇ64 ᴇɴᴄᴏᴅᴇᴅ:</b>\n\n<code>%s</code>",
		encoded,
	))
	return nil
}

// ─────────────────────────────────────────────
// .base64dec / .b64d
// ─────────────────────────────────────────────

func base64decHandler(m *telegram.NewMessage) error {
	text := argsOrReplyText(m)
	if text == "" {
		Reply(m, "⚠️ <b>ᴜsᴀɢᴇ:</b> <code>.b64d SGVsbG8gV29ybGQ=</code>")
		return nil
	}
	decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(text))
	if err != nil {
		Reply(m, "❌ <b>ɪɴᴠᴀʟɪᴅ ʙᴀsᴇ64.</b>")
		return nil
	}
	_, _ = m.Delete()
	Reply(m, fmt.Sprintf(
		"🔓 <b>ʙᴀsᴇ64 ᴅᴇᴄᴏᴅᴇᴅ:</b>\n\n<code>%s</code>",
		htmlEscape(string(decoded)),
	))
	return nil
}

// ─────────────────────────────────────────────
// .calc / .calculate
// Supported: + - * / ** % sqrt sin cos tan abs log ln floor ceil
// ─────────────────────────────────────────────

func calcHandler(m *telegram.NewMessage) error {
	expr := argsOrReplyText(m)
	if expr == "" {
		Reply(m, "⚠️ <b>ᴜsᴀɢᴇ:</b> <code>.calc 2**10 + sqrt(144)</code>")
		return nil
	}
	result, err := evalExpr(expr)
	if err != nil {
		Reply(m, fmt.Sprintf("❌ <b>ᴇʀʀᴏʀ:</b> <code>%s</code>", htmlEscape(err.Error())))
		return nil
	}
	_, _ = m.Delete()
	Reply(m, fmt.Sprintf(
		"🧮 <b>ᴇxᴘʀ:</b> <code>%s</code>\n» <b>ᴀɴsᴡᴇʀ:</b> <code>%s</code>",
		htmlEscape(expr),
		fmtFloat(result),
	))
	return nil
}

// evalExpr — simple recursive descent: handles + - * / ** % and named fns.
// Parses right-to-left for left-associative ops to get correct precedence.
func evalExpr(e string) (float64, error) {
	e = strings.TrimSpace(e)
	e = strings.ReplaceAll(e, "^", "**")

	// Parentheses
	if strings.HasPrefix(e, "(") && strings.HasSuffix(e, ")") {
		inner := e[1 : len(e)-1]
		if _, err := evalExpr(inner); err == nil {
			return evalExpr(inner)
		}
	}

	// Named functions
	for _, fn := range []struct {
		name string
		f    func(float64) float64
	}{
		{"sqrt(", math.Sqrt},
		{"sin(", math.Sin},
		{"cos(", math.Cos},
		{"tan(", math.Tan},
		{"abs(", math.Abs},
		{"log(", math.Log10},
		{"ln(", math.Log},
		{"floor(", math.Floor},
		{"ceil(", math.Ceil},
	} {
		if strings.HasPrefix(e, fn.name) && strings.HasSuffix(e, ")") {
			inner := e[len(fn.name) : len(e)-1]
			v, err := evalExpr(inner)
			if err != nil {
				return 0, err
			}
			return fn.f(v), nil
		}
	}

	// Power (**)
	if idx := strings.LastIndex(e, "**"); idx > 0 {
		l, err := evalExpr(e[:idx])
		if err != nil {
			return 0, err
		}
		r, err := evalExpr(e[idx+2:])
		if err != nil {
			return 0, err
		}
		return math.Pow(l, r), nil
	}

	// + and - (scan left-to-right, lowest precedence)
	depth := 0
	for i := len(e) - 1; i > 0; i-- {
		switch e[i] {
		case ')':
			depth++
		case '(':
			depth--
		}
		if depth != 0 {
			continue
		}
		if (e[i] == '+' || e[i] == '-') && e[i-1] != '*' && e[i-1] != '/' {
			l, err := evalExpr(e[:i])
			if err != nil {
				return 0, err
			}
			r, err := evalExpr(e[i+1:])
			if err != nil {
				return 0, err
			}
			if e[i] == '+' {
				return l + r, nil
			}
			return l - r, nil
		}
	}

	// * / %
	for i := len(e) - 1; i >= 0; i-- {
		if e[i] == '*' || e[i] == '/' || e[i] == '%' {
			l, err := evalExpr(e[:i])
			if err != nil {
				return 0, err
			}
			r, err := evalExpr(e[i+1:])
			if err != nil {
				return 0, err
			}
			switch e[i] {
			case '*':
				return l * r, nil
			case '/':
				if r == 0 {
					return 0, fmt.Errorf("division by zero")
				}
				return l / r, nil
			case '%':
				return math.Mod(l, r), nil
			}
		}
	}

	// Plain number
	v, err := strconv.ParseFloat(strings.TrimSpace(e), 64)
	if err != nil {
		return 0, fmt.Errorf("cannot parse: %q", e)
	}
	return v, nil
}

func fmtFloat(f float64) string {
	if math.IsInf(f, 0) || math.IsNaN(f) {
		return fmt.Sprintf("%v", f)
	}
	if f == math.Trunc(f) {
		return fmt.Sprintf("%.0f", f)
	}
	return strconv.FormatFloat(f, 'f', 8, 64)
}

// ─────────────────────────────────────────────
// .react — react to replied message with random emoji
// Falls back to sending the emoji as a reply if SendReaction unavailable
// ─────────────────────────────────────────────

func reactHandler(m *telegram.NewMessage) error {
	if !m.IsReply() {
		Reply(m, "↩️ ʀᴇᴘʟʏ ᴛᴏ ᴀ ᴍᴇssᴀɢᴇ ᴛᴏ ʀᴇᴀᴄᴛ.")
		return nil
	}

	replyMsg, err := m.GetReplyMessage()
	if err != nil || replyMsg == nil {
		Reply(m, "❌ ꜰᴀɪʟᴇᴅ ᴛᴏ ɢᴇᴛ ᴍᴇssᴀɢᴇ.")
		return nil
	}

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	emoji := config.EMOJI[rng.Intn(len(config.EMOJI))]

	_, _ = m.Delete()

	// SendReaction(chatId, msgId, reaction, big)
	err = m.Client.SendReaction(m.ChatID(), replyMsg.ID, emoji, false)
	if err != nil {
		// Fallback: send emoji as a reply message
		_, _ = m.Client.SendMessage(m.ChatID(), emoji, &telegram.SendOptions{
			ReplyID: int32(replyMsg.ID),
		})
	}
	return nil
}

// ─────────────────────────────────────────────
// argsOrReplyText — get command args, or fall back to replied message text
// ─────────────────────────────────────────────

func argsOrReplyText(m *telegram.NewMessage) string {
	if args := GetArgs(m); args != "" {
		return args
	}
	if m.IsReply() {
		if r, err := m.GetReplyMessage(); err == nil && r != nil {
			t := r.Text()
			return t
		}
	}
	return ""
}

// ─────────────────────────────────────────────
// REGISTER
// ─────────────────────────────────────────────

func init() {
	Register(ModuleInfo{
		Name:        "Utils",
		Description: "Base64, Calculator, React — ported from PBX",
		Commands: []CommandInfo{
			{Pattern: "base64enc", Handler: base64encHandler, Sudo: true},
			{Pattern: "b64e",      Handler: base64encHandler, Sudo: true},
			{Pattern: "base64dec", Handler: base64decHandler, Sudo: true},
			{Pattern: "b64d",      Handler: base64decHandler, Sudo: true},
			{Pattern: "calc",      Handler: calcHandler,      Sudo: true},
			{Pattern: "calculate", Handler: calcHandler,      Sudo: true},
			{Pattern: "react",     Handler: reactHandler,     Sudo: true},
		},
	})
}
