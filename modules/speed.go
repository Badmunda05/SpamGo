package modules

import (
	"fmt"
	"sync"
	"time"

	"pbxgo/database"

	"github.com/amarnathcjd/gogram/telegram"
)

/*
	Speed Control
	.setspeed 1   → 1× normal
	.setspeed 2   → 2× faster
	.setspeed 4   → 4× faster
	.setspeed 8   → 8× faster
	.setspeed 10  → 10× faster (max)
	.setspeed 0   → reset to normal
	.setspeed -1  → slower (0.5×)
	.speed        → show current multiplier

	Persisted to MongoDB — survives restarts.
*/

var (
	globalSpeedMult float64 = 1.0
	speedMu         sync.Mutex
)

// InitSpeed loads saved speed from DB on startup.
func InitSpeed() {
	mult := database.LoadSpeed()
	speedMu.Lock()
	globalSpeedMult = mult
	speedMu.Unlock()
}

// GetDelay returns base delay divided by current speed multiplier.
// 2× speed → half the delay. 0.5× speed → double the delay.
func GetDelay(base time.Duration) time.Duration {
	speedMu.Lock()
	mult := globalSpeedMult
	speedMu.Unlock()
	if mult <= 0 {
		mult = 1.0
	}
	d := time.Duration(float64(base) / mult)
	// Hard floor: 50ms (avoid Telegram flood ban)
	if d < 50*time.Millisecond {
		d = 50 * time.Millisecond
	}
	return d
}

func setSpeedMult(mult float64) {
	speedMu.Lock()
	globalSpeedMult = mult
	speedMu.Unlock()
	go database.SaveSpeed(mult)
}

func getSpeedMult() float64 {
	speedMu.Lock()
	defer speedMu.Unlock()
	return globalSpeedMult
}

// ─────────────────────────────────────────────
// .setspeed <value>
// ─────────────────────────────────────────────

func setSpeedHandler(m *telegram.NewMessage) error {
	args := GetArgs(m)
	if args == "" {
		Reply(m, "⚡ <b>sᴘᴇᴇᴅ ᴄᴏɴᴛʀᴏʟ:</b>\n"+
			"<code>.setspeed 1</code>  → 1× ɴᴏʀᴍᴀʟ\n"+
			"<code>.setspeed 2</code>  → 2× ꜰᴀsᴛᴇʀ\n"+
			"<code>.setspeed 4</code>  → 4× ꜰᴀsᴛᴇʀ\n"+
			"<code>.setspeed 8</code>  → 8× ꜰᴀsᴛᴇʀ\n"+
			"<code>.setspeed 10</code> → 10× ᴍᴀx\n"+
			"<code>.setspeed 0</code>  → ʀᴇsᴇᴛ ɴᴏʀᴍᴀʟ\n"+
			"<code>.setspeed -1</code> → sʟᴏᴡᴇʀ\n"+
			"<code>.speed</code>       → ᴄᴜʀʀᴇɴᴛ sᴘᴇᴇᴅ")
		return nil
	}

	var val float64
	fmt.Sscanf(args, "%f", &val)

	var label string
	switch {
	case val == 0:
		setSpeedMult(1.0)
		label = "1× ɴᴏʀᴍᴀʟ (ʀᴇsᴇᴛ)"
	case val < 0:
		// -1 → 0.5×, -2 → 0.33×
		mult := 1.0 / (1.0 - val)
		if mult < 0.1 {
			mult = 0.1
		}
		setSpeedMult(mult)
		label = fmt.Sprintf("%.2f× sʟᴏᴡᴇʀ", mult)
	default:
		if val > 10 {
			val = 10
		}
		setSpeedMult(val)
		label = fmt.Sprintf("%.0f× ꜰᴀsᴛᴇʀ", val)
	}

	_, _ = m.Delete()
	Reply(m, fmt.Sprintf("⚡ <b>sᴘᴇᴇᴅ:</b> <code>%s</code> <i>(ᴘᴇʀsɪsᴛᴇᴅ ᴛᴏ ᴅʙ)</i>", label))
	return nil
}

func showSpeedHandler(m *telegram.NewMessage) error {
	mult := getSpeedMult()
	_, _ = m.Delete()
	Reply(m, fmt.Sprintf("⚡ <b>ᴄᴜʀʀᴇɴᴛ sᴘᴇᴇᴅ:</b> <code>%.2f×</code>", mult))
	return nil
}

func init() {
	Register(ModuleInfo{
		Name:        "Speed",
		Description: "Global speed multiplier — persisted to MongoDB",
		Commands: []CommandInfo{
			{Pattern: "setspeed", Handler: setSpeedHandler, Sudo: true},
			{Pattern: "speed",    Handler: showSpeedHandler, Sudo: true},
		},
	})
}
