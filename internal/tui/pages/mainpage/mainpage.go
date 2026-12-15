package mainpage

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	"slv.sh/slv/internal/core/config"
	"slv.sh/slv/internal/core/session"
	"slv.sh/slv/internal/core/vaults"
	"slv.sh/slv/internal/tui/interfaces"
	"slv.sh/slv/internal/tui/logo"
	"slv.sh/slv/internal/tui/motion"
	"slv.sh/slv/internal/tui/pages"
	"slv.sh/slv/internal/tui/recent"
	"slv.sh/slv/internal/tui/theme"
)

// MainPage handles the main menu page functionality
type MainPage struct {
	pages.BasePage
	list        *tview.List
	navigation  *FormNavigation
	logoView    *tview.TextView
	logoGrid    *logo.Grid
	shimmerStop chan struct{}
}

// NewMainPage creates a new MainPage instance
func NewMainPage(tui interfaces.TUIInterface) *MainPage {
	return &MainPage{
		BasePage: *pages.NewBasePage(tui, "Main Menu"),
	}
}

// Create implements the Page interface
func (mp *MainPage) Create() tview.Primitive {
	// Create welcome message parts with subtle color variations
	colors := theme.GetCurrentPalette()

	leftPanel, leftPanelWidth := mp.createLogoPanel(colors)

	// Create a flex container for the right panel
	rightPanel := tview.NewFlex().
		SetDirection(tview.FlexRow)

	// Create the main menu list with enhanced styling
	mp.list = tview.NewList()
	mp.populateMenu()

	// Style the list
	mp.list.SetSelectedTextColor(colors.ListSelectedText).
		SetSelectedBackgroundColor(colors.ListSelectedBg).
		SetSecondaryTextColor(colors.ListSecondaryText).
		SetMainTextColor(colors.ListMainText).
		SetShortcutColor(colors.AccentBright).
		SetWrapAround(false) // Disable looping behavior
	listRow := tview.NewFlex().
		SetDirection(tview.FlexColumn).
		AddItem(nil, 10, 0, false).
		AddItem(mp.list, 0, 1, true).
		AddItem(nil, 4, 0, false)

	// Center the list vertically in the right panel
	rightPanel.AddItem(nil, 0, 1, false).
		AddItem(listRow, 16, 0, true).
		AddItem(nil, 0, 1, false)

	rightPanel.SetBorder(true).
		SetBorderColor(colors.Border)
	motion.AccentBorder(mp.GetTUI().GetApplication(), rightPanel, rightPanel)

	// Create a two-column layout using Flex.
	// We give the left panel a fixed width (art width + padding).
	content := tview.NewFlex().
		SetDirection(tview.FlexColumn).
		AddItem(leftPanel, leftPanelWidth, 0, false).
		AddItem(rightPanel, 0, 1, true)

	// Set up navigation
	mp.navigation = (&FormNavigation{}).NewFormNavigation(mp)
	mp.navigation.SetupNavigation()

	// Create layout using BasePage method
	return mp.CreateLayout(content)
}
func (mp *MainPage) populateMenu() {
	if mp.list == nil {
		return
	}
	mp.list.Clear()
	mp.list.AddItem("Vaults", "Browse, inspect, edit, share and run vault secrets", 'v', func() {
		mp.NavigateTo("vaults", false)
	})
	mp.list.AddItem("Profiles", "Manage profiles and remote sync", 'p', func() {
		mp.NavigateTo("profiles", false)
	})
	mp.list.AddItem("Environments", "Manage environments and access keys", 'e', func() {
		mp.NavigateTo("environments", false)
	})
	mp.list.AddItem("System", "System information and reset", 's', func() {
		mp.NavigateTo("system", false)
	})
	mp.list.AddItem("Help", "Shortcuts and documentation", 'h', func() {
		mp.NavigateTo("help", false)
	})
	for i, path := range recent.Load() {
		if i >= 3 {
			break
		}
		recentPath := path
		label := filepath.Base(recentPath)
		mp.list.AddItem("↺ "+label, "Recent vault · "+recentPath, 0, func() {
			mp.openRecentVault(recentPath)
		})
	}
}

func (mp *MainPage) openRecentVault(path string) {
	vault, err := vaults.Get(path)
	if err != nil {
		mp.ShowError(fmt.Sprintf("Error loading vault: %v", err))
		return
	}
	if vault.IsLocked() {
		if secretKey, err := session.GetSecretKey(); err == nil {
			_ = vault.Unlock(secretKey)
		}
	}
	recent.Add(path)
	mp.GetTUI().GetNavigation().ShowVaultDetailsWithVault(vault, path, false)
}

func (mp *MainPage) createLogoPanel(colors theme.ColorPalette) (tview.Primitive, int) {
	art := config.Art()
	logoGrid := logo.Parse(art)
	mp.logoGrid = logoGrid

	artLines := strings.Split(art, "\n")
	maxWidth := 0
	for _, line := range artLines {
		if w := len([]rune(line)); w > maxWidth {
			maxWidth = w
		}
	}

	logoText := tview.NewTextView().
		SetText(logoGrid.FinalText()).
		SetTextAlign(tview.AlignCenter).
		SetDynamicColors(true).
		SetWrap(false)
	mp.logoView = logoText

	titleText := fmt.Sprintf("[%s]Secure Local Vault[-]", theme.MarkupColor(colors.AccentBright))
	titleView := tview.NewTextView().
		SetDynamicColors(true).
		SetTextAlign(tview.AlignCenter).
		SetText(titleText).
		SetTextColor(colors.TextPrimary)

	infoLines := "[#858a8e]Made with ❤️  from 🇮🇳  for a secure decentralized future.[-]"
	footerLen := len("Made with ❤️  from 🇮🇳  for a secure decentralized future.") + 4
	titleLen := len("Secure Local Vault") + 4

	infoView := tview.NewTextView().
		SetDynamicColors(true).
		SetTextAlign(tview.AlignCenter).
		SetText(infoLines).
		SetTextColor(colors.TextPrimary)

	flex := tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(nil, 0, 1, false).
		AddItem(logoText, len(artLines)+1, 0, false).
		AddItem(nil, 1, 0, false).
		AddItem(titleView, 1, 0, false).
		AddItem(nil, 1, 0, false).
		AddItem(infoView, 2, 0, false).
		AddItem(nil, 0, 1, false)

	flex.SetBorder(true).
		SetBorderColor(colors.Border)

	finalWidth := maxWidth
	if footerLen > finalWidth {
		finalWidth = footerLen
	}
	if titleLen > finalWidth {
		finalWidth = titleLen
	}
	return flex, finalWidth
}

func waitShimmer(d time.Duration, stop <-chan struct{}) bool {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-stop:
		return false
	case <-timer.C:
		return true
	}
}

// OnHide stops any running logo animation when navigating away from home.
func (mp *MainPage) OnHide() {
	mp.stopShimmer()
	if mp.logoView != nil && mp.logoGrid != nil {
		mp.logoView.SetText(mp.logoGrid.FinalText())
	}
}

func (mp *MainPage) stopShimmer() {
	if mp.shimmerStop != nil {
		close(mp.shimmerStop)
		mp.shimmerStop = nil
	}
}

func (mp *MainPage) startShimmer() {
	if mp.logoView == nil || mp.logoGrid == nil {
		return
	}
	mp.stopShimmer()
	mp.logoView.SetText(mp.logoGrid.FinalText())
	if !motion.Enabled() {
		return
	}
	stop := make(chan struct{})
	mp.shimmerStop = stop
	app := mp.GetTUI().GetApplication()
	go func() {
		if !waitShimmer(4*time.Second, stop) {
			return
		}
		for {
			if !mp.runShimmer(app, stop) {
				return
			}
			if !waitShimmer(9*time.Second, stop) {
				return
			}
		}
	}()
}

func (mp *MainPage) runShimmer(app *tview.Application, stop <-chan struct{}) bool {
	const (
		frames   = 16
		interval = 32 * time.Millisecond
	)
	for frame := 0; frame <= frames; frame++ {
		center := -0.18 + float64(frame)/float64(frames)*1.36
		text := mp.logoGrid.FinalText()
		if frame > 0 && frame < frames {
			text = mp.logoGrid.ShimmerFrame(center)
		}
		update := text
		app.QueueUpdateDraw(func() {
			if mp.shimmerStop != stop || mp.logoView == nil {
				return
			}
			mp.logoView.SetText(update)
		})
		if frame < frames {
			if !waitShimmer(interval, stop) {
				return false
			}
		}
	}
	return true
}

// Refresh implements the Page interface
func (mp *MainPage) Refresh() {
	// Main page doesn't need refresh logic
}

// HandleInput implements the Page interface
func (mp *MainPage) HandleInput(event *tcell.EventKey) *tcell.EventKey {
	// Main page doesn't handle specific input
	return event
}

// GetTitle implements the Page interface
func (mp *MainPage) GetTitle() string {
	return mp.BasePage.GetTitle()
}
