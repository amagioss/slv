package components

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/rivo/tview"
	"slv.sh/slv/internal/tui/interfaces"
	"slv.sh/slv/internal/tui/motion"
	"slv.sh/slv/internal/tui/theme"
)

// StatusBar represents the two-line status bar component.
type StatusBar struct {
	tui        interfaces.TUIInterface
	container  *tview.Flex
	statusLine *tview.TextView
	hintLine   *tview.TextView
	pageName   string
	customHelp string

	message    string
	messageErr bool
	msgGen     int
	busyLabel  string
	busyStop   chan struct{}
}

// NewStatusBar creates a new StatusBar component.
func NewStatusBar(tui interfaces.TUIInterface) *StatusBar {
	sb := &StatusBar{tui: tui}
	sb.createComponent()
	sb.UpdateStatus("")
	return sb
}

func (sb *StatusBar) createComponent() {
	colors := theme.GetCurrentPalette()
	newLine := func() *tview.TextView {
		tv := tview.NewTextView().
			SetDynamicColors(true).
			SetRegions(true).
			SetWordWrap(false).
			SetTextAlign(tview.AlignLeft)
		tv.SetTextColor(colors.TextPrimary)
		tv.SetBackgroundColor(colors.Background)
		return tv
	}
	sb.statusLine = newLine()
	sb.hintLine = newLine()

	sb.container = tview.NewFlex().SetDirection(tview.FlexRow)
	sb.container.AddItem(sb.statusLine, 1, 0, false)
	sb.container.AddItem(sb.hintLine, 1, 0, false)
	sb.container.SetBorder(true).
		SetBorderColor(colors.Border).
		SetTitle(" Status ").
		SetTitleAlign(tview.AlignLeft).
		SetTitleColor(colors.MainContentTitle)
}

// Render returns the primitive for this component.
func (sb *StatusBar) Render() tview.Primitive {
	return sb.container
}

// Refresh refreshes the component with current data.
func (sb *StatusBar) Refresh() {
	sb.UpdateStatus(sb.pageName)
}

// SetFocus sets focus on the component.
func (sb *StatusBar) SetFocus(focus bool) {}

// UpdateStatus updates the page name and renders the status bar.
func (sb *StatusBar) UpdateStatus(pageName string) {
	sb.pageName = pageName
	sb.render(false)
}

// SetCustomHelp sets the contextual key hints line.
func (sb *StatusBar) SetCustomHelp(helpText string) {
	sb.customHelp = helpText
	sb.Refresh()
}

// ClearCustomHelp clears the contextual key hints line.
func (sb *StatusBar) ClearCustomHelp() {
	sb.customHelp = ""
	sb.Refresh()
}

// SetPageName sets the current page name.
func (sb *StatusBar) SetPageName(pageName string) {
	sb.UpdateStatus(pageName)
}

func semanticMessageColor(msg string) (bool, bool) {
	lower := strings.ToLower(msg)
	switch {
	case strings.Contains(lower, "error") || strings.Contains(lower, "failed") || strings.Contains(lower, "cannot") || strings.Contains(lower, "invalid"):
		return true, false
	case strings.Contains(lower, "copied") || strings.Contains(lower, "success") || strings.Contains(lower, "created") ||
		strings.Contains(lower, "updated") || strings.Contains(lower, "edited") || strings.Contains(lower, "synced") ||
		strings.Contains(lower, "deleted") || strings.Contains(lower, "refreshed") || strings.Contains(lower, "imported") ||
		strings.Contains(lower, "exported") || strings.Contains(lower, "added") || strings.Contains(lower, "saved") ||
		strings.Contains(lower, "registered") || strings.Contains(lower, "completed") || strings.Contains(lower, "activated") ||
		strings.Contains(lower, "granted") || strings.Contains(lower, "dereferenced") || strings.Contains(lower, "referenced"):
		return false, true
	}
	return false, false
}

// Notify shows a transient status message on the first line.
func (sb *StatusBar) Notify(message string) {
	isErr, isSuccess := semanticMessageColor(message)
	sb.msgGen++
	gen := sb.msgGen
	sb.message = message
	sb.messageErr = isErr
	sb.render(isErr || isSuccess)
	app := sb.tui.GetApplication()
	if app != nil {
		time.AfterFunc(4*time.Second, func() {
			app.QueueUpdateDraw(func() {
				if sb.msgGen != gen || sb.busyLabel != "" {
					return
				}
				sb.message = ""
				sb.messageErr = false
				sb.render(false)
			})
		})
	}
}

var spinnerFrames = []string{"|", "/", "-", "\\"}

// StartBusy shows an animated spinner with the given label.
func (sb *StatusBar) StartBusy(label string) {
	sb.StopBusy()
	sb.msgGen++
	sb.message = label
	sb.messageErr = false
	stop := make(chan struct{})
	sb.busyStop = stop
	sb.busyLabel = label
	sb.render(false)
	app := sb.tui.GetApplication()
	if app == nil {
		return
	}
	go func() {
		frame := 0
		ticker := time.NewTicker(110 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-stop:
				return
			case <-ticker.C:
				frame = (frame + 1) % len(spinnerFrames)
				text := fmt.Sprintf("%s %s", label, spinnerFrames[frame])
				app.QueueUpdateDraw(func() {
					select {
					case <-stop:
						return
					default:
					}
					sb.message = text
					sb.render(false)
				})
			}
		}
	}()
}

// StopBusy stops the spinner and clears the transient message.
func (sb *StatusBar) StopBusy() {
	if sb.busyStop != nil {
		close(sb.busyStop)
		sb.busyStop = nil
	}
	if sb.busyLabel != "" {
		sb.busyLabel = ""
		sb.msgGen++
		sb.message = ""
		sb.messageErr = false
		sb.render(false)
	}
}

func (sb *StatusBar) render(flash bool) {
	colors := theme.GetCurrentPalette()
	accent := theme.MarkupColor(colors.AccentBright)
	text := theme.MarkupColor(colors.TextPrimary)
	dim := theme.MarkupColor(colors.Border)

	// Line 1: page + transient message (or global keys when idle).
	var status strings.Builder
	if sb.pageName != "" {
		status.WriteString(fmt.Sprintf("[%s]Page:[%s] %s", accent, text, sb.pageName))
	}
	msgColor := text
	if sb.messageErr {
		msgColor = theme.MarkupColor(colors.Error)
	} else {
		_, ok := semanticMessageColor(sb.message)
		if ok {
			msgColor = theme.MarkupColor(colors.Success)
		}
	}
	if sb.message != "" {
		if sb.pageName != "" {
			status.WriteString(fmt.Sprintf(" [%s]| ", dim))
		}
		status.WriteString(fmt.Sprintf("[%s]%s", msgColor, tview.Escape(sb.message)))
	} else {
		if sb.pageName != "" {
			status.WriteString(fmt.Sprintf(" [%s]| ", dim))
		}
		status.WriteString(fmt.Sprintf("[%s]F1/?:[%s] Help [%s]| [%s]Esc:[%s] Back [%s]| [%s]Ctrl+C:[%s] Quit",
			accent, text, dim, accent, text, dim, accent, text))
	}
	sb.statusLine.SetText(status.String())

	// Line 2: contextual key hints.
	if sb.customHelp != "" {
		sb.hintLine.SetText(colorizeHelp(sb.customHelp, accent, text, dim))
	} else {
		sb.hintLine.SetText("")
	}

	if flash && sb.pageName != "" {
		highlight := colors.Success
		if sb.messageErr {
			highlight = colors.Error
		}
		motion.PulseBorder(sb.tui.GetApplication(), sb.container, sb.container, colors.Border, highlight)
	}
}

var helpMultiKeyRe = regexp.MustCompile(`(Shift\+Tab|Ctrl\+[A-Z]|Backspace|Enter|Tab|F1|Esc|↑/↓|↑↓|←|→):`)

var helpSingleKeyRe = regexp.MustCompile(`(^|[ |])([a-z]):`)

func colorizeHelp(help, accent, text, dim string) string {
	result := helpMultiKeyRe.ReplaceAllString(help, "["+accent+"]$1:["+text+"]")
	result = helpSingleKeyRe.ReplaceAllString(result, "$1["+accent+"]$2:["+text+"]")
	result = strings.ReplaceAll(result, " | ", " ["+dim+"]| ["+text+"]")
	return "[" + text + "]" + result
}
