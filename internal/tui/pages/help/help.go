package help

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	"slv.sh/slv/internal/tui/interfaces"
	"slv.sh/slv/internal/tui/pages"
	"slv.sh/slv/internal/tui/theme"
)

// HelpPage handles the help page functionality
type HelpPage struct {
	pages.BasePage
}

// NewHelpPage creates a new HelpPage instance
func NewHelpPage(tui interfaces.TUIInterface) *HelpPage {
	return &HelpPage{
		BasePage: *pages.NewBasePage(tui, "Help"),
	}
}

// Create implements the Page interface
func (hp *HelpPage) Create() tview.Primitive {
	helpText := `[yellow]SLV TUI Help[white]

[yellow]Global:[white]
- 1: Vaults    2: Profiles    3: Environments    4: System    5: Help
- F1: Full help page
- ?: Contextual help for the current view
- Esc: Back / close modal
- q: Back one level (quits from main menu)
- Ctrl+C: Quit from anywhere
- Arrow keys or j/k: Navigate
- Enter: Select / open
- Tab / Shift+Tab: Switch panes or form fields
- Ctrl+V: Paste into form fields

[yellow]Common list & table keys:[white]
- a: Add / new          e: Edit
- d: Delete             c: Copy
- r: Refresh            /: Search or filter
- m: Actions menu       Space: Toggle / reveal

[yellow]Main Menu:[white]
- v: Vaults | p: Profiles | e: Environments | s: System | h: Help
- Enter: Open selected item

[yellow]Vault Browser:[white]
- Enter / →: Open directory or vault
- ← / Backspace: Parent directory
- Tab: Switch directories / vault files
- a: New vault | e: Edit vault | d: Delete vault | r: Refresh
- /: Filter vault files
- m: Actions (rename, recursive search, details summary, refresh)
- Recent vaults appear on the main menu for quick reopen

[yellow]Vault View:[white]
- Tab: Switch Metadata / Access / Items tables
- Enter: View secret or accessor details
- c: Copy selected secret value
- a / e / d: Add / edit / delete secret (Items table)
- e: Edit vault metadata and access (Metadata or Access table)
- l: Lock / unlock vault      r: Reload vault
- /: Filter secrets (Items table)
- m: Actions (import, export vault/selected secret, update metadata, K8s secret
     transform, ref, deref, run, edit metadata & access, grant K8s access)
- Esc / q: Back to vault browser

[yellow]Environments:[white]
- Tab: Switch panels and search box
- Enter: View environment details
- Enter (details): Edit selected field (Name / Email / Tags)
- a: New environment wizard
- e: Edit selected environment (Name / Email / Tags)
- d: Delete selected environment from active profile
- c: Copy selected field / environment value / public key
- /: Focus search (name, email, tag, public key or SLV_EDS_)
- r: Refresh      m: Environment actions
- Actions menu: copy EDS, delete, set root, register self, show root/self/K8s
- Backspace / Esc: Back from details or EDS to search

[yellow]Profiles:[white]
- Enter: Activate selected profile
- a: New profile (git / http remote)
- s: Sync active profile
- d: Delete selected profile
- r: Refresh      c: Copy profile name      /: Filter      m: Actions

[yellow]System:[white]
- ↑/↓: Navigate actions
- Enter: Run selected action
- r: Refresh system info
- c: Copy system info
- Reset local installation is available in the Actions list (with confirmation)

[yellow]Vault New / Edit & Forms:[white]
- Tab / Shift+Tab: Next / previous field or button
- ↑/↓: Move between fields in multi-section forms
- Space: Toggle checkbox
- Enter: Next field / activate button
- Ctrl+S: Save / create / update (in forms)
- Esc: Cancel / back
- Enter: Search and add environment access

[yellow]Modals:[white]
- Esc: Close / cancel
- Tab: Move between fields and buttons
- Enter: Activate button
- Ctrl+S: Save form
- c (text viewers): Copy content to clipboard

[yellow]Legacy shortcuts:[white]
- Ctrl+N (new), Ctrl+E (edit), Ctrl+D (delete), Ctrl+S (save/sync),
  Ctrl+R (refresh/rename) remain supported as aliases in most views.

[yellow]Appearance:[white]
- Subtle transition effects and semantic colors are enabled by default.
- Set SLV_TUI_MOTION=off to disable animations and pulses.

[yellow]For more information:[white]
Visit slv.sh or use the 'slv --help' CLI commands.`

	text := tview.NewTextView().
		SetText(helpText).
		SetDynamicColors(true).
		SetTextAlign(tview.AlignLeft).
		SetScrollable(true).
		SetWrap(true)

	// Style the text
	colors := theme.GetCurrentPalette()
	text.SetTextColor(colors.TextPrimary)

	// Update status bar
	hp.UpdateStatus("Help - Press ESC to go back")

	// Create layout using BasePage method
	return hp.CreateLayout(text)
}

// Refresh implements the Page interface
func (hp *HelpPage) Refresh() {
	// Help page doesn't need refresh logic
}

// HandleInput implements the Page interface
func (hp *HelpPage) HandleInput(event *tcell.EventKey) *tcell.EventKey {
	return event
}

// GetTitle implements the Page interface
func (hp *HelpPage) GetTitle() string {
	return hp.BasePage.GetTitle()
}
