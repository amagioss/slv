package navigation

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// HandleEscape handles the escape key based on current context
func (n *Navigation) HandleEscape() *tcell.EventKey {
	currentPage := n.app.GetRouter().GetCurrentPage()
	if page, exists := n.pageInstances[currentPage]; exists && page != nil {
		if handler, ok := page.(interface{ HandleEscape() bool }); ok {
			if handler.HandleEscape() {
				return nil
			}
		}
	}
	switch currentPage {
	case "main":
		// On main page, escape quits the app
		n.app.Quit()
		return nil
	case "help":
		// On help page, escape goes back
		n.GoBack()
		return nil
	default:
		// On other pages, escape goes back
		n.GoBack()
		return nil
	}
}

// setupInputHandling sets up global input handling for the navigation
func (n *Navigation) setupInputHandling() {
	n.app.GetApplication().SetInputCapture(n.handleGlobalInput)
}

func (n *Navigation) isTypingFocus() bool {
	switch n.app.GetApplication().GetFocus().(type) {
	case *tview.InputField, *tview.TextArea, *tview.Form, *tview.Checkbox, *tview.Button:
		return true
	}
	return false
}

// handleGlobalInput handles global input events
func (n *Navigation) handleGlobalInput(event *tcell.EventKey) *tcell.EventKey {
	switch event.Key() {
	case tcell.KeyCtrlC:
		n.app.Quit()
		return nil
	case tcell.KeyF1:
		n.ShowHelp(false)
		return nil
	case tcell.KeyEsc:
		if n.app.CloseModal() {
			return nil
		}
		return n.HandleEscape()
	case tcell.KeyRune:
		if !n.app.HasOpenModal() && !n.isTypingFocus() {
			switch event.Rune() {
			case '?':
				n.ShowContextHelp()
				return nil
			case '1':
				n.NavigateTo("vaults", false)
				return nil
			case '2':
				n.NavigateTo("profiles", false)
				return nil
			case '3':
				n.NavigateTo("environments", false)
				return nil
			case '4':
				n.NavigateTo("system", false)
				return nil
			case '5':
				n.NavigateTo("help", false)
				return nil
			case 'q', 'Q':
				n.HandleEscape()
				return nil
			}
		}
	}
	return event
}
