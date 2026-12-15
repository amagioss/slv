package profiles

import (
	"github.com/gdamore/tcell/v2"
	"slv.sh/slv/internal/tui/motion"
)

type FormNavigation struct {
	pp        *ProfilesPage
	helpTexts map[string]string
}

func (fn *FormNavigation) NewFormNavigation(pp *ProfilesPage) *FormNavigation {
	return &FormNavigation{pp: pp, helpTexts: make(map[string]string)}
}

func (fn *FormNavigation) SetupNavigation() {
	fn.helpTexts["profiles"] = "Profiles: ↑/↓ Navigate | Enter: Activate | a: New | s: Sync | d: Delete | r: Refresh | c: Copy | /: Filter | m: Actions | Esc: Back"
	fn.pp.profileList.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyCtrlN:
			fn.pp.newProfileMenu()
			return nil
		case tcell.KeyCtrlD:
			fn.pp.deleteSelected()
			return nil
		case tcell.KeyCtrlS:
			fn.pp.syncActive()
			return nil
		case tcell.KeyCtrlR:
			fn.pp.reload()
			fn.pp.Notify("Refreshed profiles")
			return nil
		case tcell.KeyRune:
			switch event.Rune() {
			case 'a', 'A', 'n', 'N':
				fn.pp.newProfileMenu()
				return nil
			case 'c', 'C':
				fn.pp.copySelected()
				return nil
			case 'd', 'D':
				fn.pp.deleteSelected()
				return nil
			case 's', 'S':
				fn.pp.syncActive()
				return nil
			case 'm', 'M':
				fn.pp.actionsMenu()
				return nil
			case '/':
				fn.pp.filterForm()
				return nil
			case 'r', 'R':
				fn.pp.reload()
				fn.pp.Notify("Refreshed profiles")
				return nil
			}
		}
		return event
	})
	fn.pp.GetTUI().GetApplication().SetFocus(fn.pp.profileList)
	app := fn.pp.GetTUI().GetApplication()
	motion.SetFocusBorder(app, fn.pp.profileList, fn.pp.profileList)
	fn.updateHelpText()
}

func (fn *FormNavigation) updateHelpText() {
	if help, ok := fn.helpTexts["profiles"]; ok {
		fn.pp.UpdateStatus(help)
	}
}
