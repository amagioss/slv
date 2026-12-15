package navigation

import (
	"fmt"

	"github.com/rivo/tview"
)

// addPage adds a page to the navigation (now uses Router infrastructure)
func (n *Navigation) addPage(name string, page tview.Primitive) {
	n.app.GetRouter().AddPageToMainComponent(name, page, n.app.GetComponents())
}

// setCurrentPage sets the current active page (now uses Router infrastructure)
func (n *Navigation) hidePage(name string) {
	if name == "" {
		return
	}
	if page, exists := n.pageInstances[name]; exists && page != nil {
		if handler, ok := page.(interface{ OnHide() }); ok {
			handler.OnHide()
		}
	}
}

func (n *Navigation) setCurrentPage(name string, replace bool) {
	if old := n.GetCurrentPage(); old != "" && old != name {
		n.hidePage(old)
	}
	n.app.GetRouter().NavigateToPage(name, n.app.GetComponents(), replace)
	n.UpdateStatus()
}

// GoBack navigates to the previous page (now uses Router infrastructure)
func (n *Navigation) GoBack() {
	// Save current page state before navigating back
	n.saveCurrentPageState()
	n.hidePage(n.GetCurrentPage())

	if err := n.app.GetRouter().GoBackWithComponents(n.app.GetComponents()); err != nil {
		// If no pages in stack, show error
		n.app.ShowError("No previous page to go back to")
		return
	}

	// Restore navigation state for the page we just navigated back to
	currentPage := n.app.GetRouter().GetCurrentPage()
	if page, exists := n.pageInstances[currentPage]; exists && page != nil {
		// Restore navigation state (this will update help text)
		page.RestoreNavigationState()

		// Only refresh pages that have meaningful refresh logic
		// Skip refresh for static pages (like main page)
		switch currentPage {
		case "main", "help", "system":
			// These pages don't need refresh - they're static
		default:
			// Refresh data-driven pages to show current state
			page.Refresh()
		}
	}
	n.UpdateStatus()
}

// NavigateTo navigates to a specific page
func (n *Navigation) NavigateTo(pageName string, replace bool) {
	// Save current page state before navigating away
	n.saveCurrentPageState()

	switch pageName {
	case "main":
		n.ShowMainMenu(replace)
	case "vaults":
		n.ShowVaults(replace)
	case "profiles":
		n.ShowProfiles(replace)
	case "environments":
		n.ShowEnvironments(replace)
	case "help":
		n.ShowHelp(replace)
	case "system":
		n.ShowSystem(replace)
	case "new-vault":
		n.ShowNewVault(replace)
	default:
		n.app.ShowError(fmt.Sprintf("Unknown page: %s", pageName))
	}
}

// GetCurrentPage returns the current page name
func (n *Navigation) GetCurrentPage() string {
	return n.app.GetRouter().GetCurrentPage()
}

// GetPageStack returns the page stack
func (n *Navigation) GetPageStack() []string {
	return n.app.GetRouter().GetPageStack()
}

// ClearStack clears the page stack
func (n *Navigation) ClearStack() {
	n.app.GetRouter().ClearStack()
}
