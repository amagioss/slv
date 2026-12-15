// Package motion provides subtle, cancellable terminal transitions.
package motion

import (
	"os"
	"strings"
	"sync"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	"slv.sh/slv/internal/tui/theme"
)

// BorderSetter is implemented by primitives embedding *tview.Box.
type BorderSetter interface {
	SetBorderColor(tcell.Color) *tview.Box
}

// Enabled reports whether subtle motion effects are enabled.
func Enabled() bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("SLV_TUI_MOTION"))) {
	case "0", "off", "false", "no", "disable", "disabled":
		return false
	}
	return true
}

var (
	activeMu sync.Mutex
	active   = make(map[any]chan struct{})
)

func cancel(key any) {
	activeMu.Lock()
	if ch, ok := active[key]; ok {
		close(ch)
		delete(active, key)
	}
	activeMu.Unlock()
}

func blend(a, b tcell.Color, t float64) tcell.Color {
	ar, ag, ab := a.RGB()
	br, bg, bb := b.RGB()
	if ar < 0 || ag < 0 || ab < 0 || br < 0 || bg < 0 || bb < 0 {
		if t < 0.5 {
			return a
		}
		return b
	}
	lerp := func(x, y int32) int32 {
		return int32(float64(x)*(1-t) + float64(y)*t)
	}
	return tcell.NewRGBColor(lerp(br, ar), lerp(bg, ag), lerp(bb, ab))
}

// PulseBorder fades a primitive's border from a highlight color back to the
// base color. Repeated calls on the same key restart the pulse.
func PulseBorder(app *tview.Application, key any, target BorderSetter, base, highlight tcell.Color) {
	if target == nil {
		return
	}
	cancel(key)
	if app == nil || !Enabled() {
		target.SetBorderColor(base)
		return
	}
	ch := make(chan struct{})
	activeMu.Lock()
	active[key] = ch
	activeMu.Unlock()

	steps := []float64{1.0, 0.65, 0.3, 0.0}
	delay := 60 * time.Millisecond
	go func() {
		defer func() {
			activeMu.Lock()
			if active[key] == ch {
				delete(active, key)
			}
			activeMu.Unlock()
		}()
		for i, t := range steps {
			if i == 0 {
				t = 0.85
			}
			color := blend(highlight, base, t)
			select {
			case <-ch:
				return
			default:
			}
			app.QueueUpdateDraw(func() {
				target.SetBorderColor(color)
			})
			if i < len(steps)-1 {
				select {
				case <-ch:
					return
				case <-time.After(delay):
				}
			}
		}
	}()
}

// FocusBorder pulses a border with the standard focus accent.
func FocusBorder(app *tview.Application, key any, target BorderSetter) {
	if target == nil {
		return
	}
	p := theme.GetCurrentPalette()
	if !Enabled() {
		target.SetBorderColor(p.Focus)
		return
	}
	PulseBorder(app, key, target, p.Focus, tcell.Color255)
}

// AccentBorder pulses a border with the bright accent color.
func AccentBorder(app *tview.Application, key any, target BorderSetter) {
	if target == nil {
		return
	}
	p := theme.GetCurrentPalette()
	if !Enabled() {
		target.SetBorderColor(p.Accent)
		return
	}
	PulseBorder(app, key, target, p.Border, p.AccentBright)
}

// SemanticBorder pulses a border with a semantic highlight color.
func SemanticBorder(app *tview.Application, key any, target BorderSetter, highlight tcell.Color) {
	if target == nil {
		return
	}
	p := theme.GetCurrentPalette()
	if !Enabled() {
		target.SetBorderColor(highlight)
		return
	}
	PulseBorder(app, key, target, p.Border, highlight)
}

// SetFocusBorder statically emphasizes the focused border and pulses it.
func SetFocusBorder(app *tview.Application, key any, target BorderSetter) {
	if target == nil {
		return
	}
	p := theme.GetCurrentPalette()
	target.SetBorderColor(p.Focus)
	if !Enabled() {
		return
	}
	FocusBorder(app, key, target)
}

// ClearFocusBorder returns a border to the default state.
func ClearFocusBorder(target BorderSetter) {
	if target == nil {
		return
	}
	p := theme.GetCurrentPalette()
	target.SetBorderColor(p.Border)
}
