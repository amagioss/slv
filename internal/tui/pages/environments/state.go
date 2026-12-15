package environments

import "github.com/rivo/tview"

// SaveNavigationState saves the current navigation state
func (ep *EnvironmentsPage) SaveNavigationState() {
	// Environments page doesn't need to save state yet
}

// RestoreNavigationState restores the saved navigation state
func (ep *EnvironmentsPage) RestoreNavigationState() {
	if ep.navigation == nil || len(ep.navigation.focusGroup) == 0 {
		return
	}
	if ep.navigation.currentFocus < 0 || ep.navigation.currentFocus >= len(ep.navigation.focusGroup) {
		ep.navigation.currentFocus = len(ep.navigation.focusGroup) - 1
	}
	component := ep.navigation.focusGroup[ep.navigation.currentFocus]
	if table, ok := component.(*tview.Table); ok {
		ep.navigation.resetSelectable()
		table.SetSelectable(true, false)
	}
	ep.GetTUI().GetApplication().SetFocus(component)
	ep.navigation.highlightFocus()
	ep.navigation.updateHelpText()
}

// ClearNavigationState clears the navigation state
func (ep *EnvironmentsPage) ClearNavigationState() {
	// Environments page doesn't need to clear state yet
}
