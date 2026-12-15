package system

import (
	"github.com/gdamore/tcell/v2"
	"slv.sh/slv/internal/tui/clipboard"
	"slv.sh/slv/internal/tui/motion"
)

type FormNavigation struct {
	sp        *SystemPage
	helpTexts map[string]string
}

func (fn *FormNavigation) NewFormNavigation(sp *SystemPage) *FormNavigation {
	return &FormNavigation{sp: sp, helpTexts: make(map[string]string)}
}

func (fn *FormNavigation) SetupNavigation() {
	fn.helpTexts["actions"] = "System: ↑/↓ Navigate | Enter: Run action | r: Refresh | c: Copy info | Esc: Back"
	fn.updateHelpText()
	fn.sp.actionsList.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyRune {
			switch event.Rune() {
			case 'r', 'R':
				fn.sp.Refresh()
				fn.sp.Notify("Refreshed system information")
				return nil
			case 'c', 'C':
				clipboard.Write(clipboard.FmtText, []byte(fn.sp.infoText()))
				fn.sp.Notify("Copied system info to clipboard")
				return nil
			}
		}
		return event
	})
	app := fn.sp.GetTUI().GetApplication()
	app.SetFocus(fn.sp.actionsList)
	motion.SetFocusBorder(app, fn.sp.actionsList, fn.sp.actionsList)
}

func (fn *FormNavigation) updateHelpText() {
	if help, ok := fn.helpTexts["actions"]; ok {
		fn.sp.UpdateStatus(help)
	}
}
