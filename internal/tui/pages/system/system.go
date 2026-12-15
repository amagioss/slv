package system

import (
	"fmt"
	"runtime"
	"strings"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	"slv.sh/slv/internal/core/config"
	"slv.sh/slv/internal/core/environments"
	"slv.sh/slv/internal/core/profiles"
	"slv.sh/slv/internal/tui/clipboard"
	"slv.sh/slv/internal/tui/interfaces"
	"slv.sh/slv/internal/tui/motion"
	"slv.sh/slv/internal/tui/pages"
	"slv.sh/slv/internal/tui/theme"
)

// SystemPage shows local system information and maintenance actions.
type SystemPage struct {
	pages.BasePage
	infoTable   *tview.Table
	actionsList *tview.List
	navigation  *FormNavigation
	mainFlex    *tview.Flex
}

func NewSystemPage(tui interfaces.TUIInterface) *SystemPage {
	sp := &SystemPage{
		BasePage: *pages.NewBasePage(tui, "System"),
	}
	sp.refresh()
	sp.mainFlex = sp.createMainSection()
	sp.navigation = (&FormNavigation{}).NewFormNavigation(sp)
	sp.navigation.SetupNavigation()
	return sp
}

func (sp *SystemPage) Create() tview.Primitive {
	sp.SetTitle("System")
	return sp.CreateLayout(sp.mainFlex)
}

func (sp *SystemPage) Refresh() {
	sp.refresh()
	sp.navigation.updateHelpText()
}

func (sp *SystemPage) SaveNavigationState()  {}
func (sp *SystemPage) ClearNavigationState() {}
func (sp *SystemPage) RestoreNavigationState() {
	if sp.navigation != nil {
		sp.GetTUI().GetApplication().SetFocus(sp.actionsList)
		sp.navigation.updateHelpText()
	}
}

func (sp *SystemPage) HandleInput(event *tcell.EventKey) *tcell.EventKey { return event }
func (sp *SystemPage) GetTitle() string                                  { return sp.BasePage.GetTitle() }

func (sp *SystemPage) createMainSection() *tview.Flex {
	colors := theme.GetCurrentPalette()

	sp.infoTable = tview.NewTable()
	sp.infoTable.SetBorder(true).
		SetTitle("System Information").
		SetTitleAlign(tview.AlignLeft).
		SetTitleColor(colors.AccentBright).
		SetBorderColor(colors.Border)
	sp.infoTable.SetSelectable(false, false)
	sp.populateInfo()

	sp.actionsList = tview.NewList()
	sp.actionsList.SetBorder(true).
		SetTitle("Actions").
		SetTitleAlign(tview.AlignLeft).
		SetTitleColor(colors.AccentBright).
		SetBorderColor(colors.Border)
	sp.actionsList.SetSelectedTextColor(colors.ListSelectedText).
		SetSelectedBackgroundColor(colors.ListSelectedBg).
		SetSecondaryTextColor(colors.ListSecondaryText).
		SetMainTextColor(colors.ListMainText).
		SetShortcutColor(colors.AccentBright).
		SetWrapAround(false)
	sp.actionsList.AddItem("Refresh", "Reload system information", 'r', func() {
		sp.Refresh()
		sp.Notify("Refreshed system information")
	})
	sp.actionsList.AddItem("Copy system info", "Copy the information table to clipboard", 'c', func() {
		clipboard.Write(clipboard.FmtText, []byte(sp.infoText()))
		sp.Notify("Copied system info to clipboard")
	})
	sp.actionsList.AddItem("Help", "View shortcuts and help", 'h', func() {
		sp.GetTUI().GetNavigation().ShowHelp(false)
	})
	sp.actionsList.AddItem(fmt.Sprintf("[%s]Reset local installation[-]", theme.MarkupColor(colors.Error)), "Remove all local profiles, environments and data", 0, func() {
		sp.confirmReset()
	})

	content := tview.NewFlex().
		SetDirection(tview.FlexColumn).
		AddItem(sp.infoTable, 0, 3, false).
		AddItem(sp.actionsList, 0, 2, true)

	flex := tview.NewFlex().SetDirection(tview.FlexRow).AddItem(content, 0, 1, true)
	return flex
}

func (sp *SystemPage) profileSummary() (string, string) {
	names, err := profiles.List()
	if err != nil {
		return "unavailable", ""
	}
	active := ""
	if name, err := profiles.GetActiveProfileName(); err == nil {
		active = name
	}
	return fmt.Sprintf("%d", len(names)), active
}

func (sp *SystemPage) infoRows() [][2]string {
	builtAt := ""
	if t, err := time.Parse(time.RFC3339, config.GetCommitDate()); err == nil {
		builtAt = t.Local().Format("02 Jan 2006 03:04:05 PM MST")
	}
	profileCount, activeProfile := sp.profileSummary()
	selfDesc := "none"
	if self := environments.GetSelf(); self != nil {
		if self.Name != "" {
			selfDesc = self.Name + " (" + string(self.EnvType) + ")"
		} else {
			selfDesc = "registered"
		}
	}
	motionState := "enabled"
	if !motion.Enabled() {
		motionState = "disabled"
	}
	rows := [][2]string{
		{"Version", config.GetVersion()},
		{"Git Commit", valueOrDash(config.GetFullCommit())},
		{"Built At", valueOrDash(builtAt)},
		{"Release", valueOrDash(config.GetReleaseURL())},
		{"Platform", runtime.GOOS + "/" + runtime.GOARCH},
		{"Go Version", runtime.Version()},
		{"App Data Dir", config.GetAppDataDir()},
		{"Profiles", fmt.Sprintf("%s (active: %s)", profileCount, valueOrDash(activeProfile))},
		{"Self Environment", selfDesc},
		{"TUI Motion", motionState},
	}
	return rows
}

func valueOrDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

func (sp *SystemPage) populateInfo() {
	colors := theme.GetCurrentPalette()
	sp.infoTable.Clear()
	row := 0
	for i, r := range sp.infoRows() {
		if i > 0 {
			row++
		}
		sp.infoTable.SetCell(row, 0, tview.NewTableCell(r[0]).
			SetTextColor(colors.InfoTableLabel).
			SetMaxWidth(18))
		sp.infoTable.SetCell(row, 1, tview.NewTableCell(r[1]).
			SetTextColor(colors.TableValue).
			SetExpansion(1))
		row++
	}
}

func (sp *SystemPage) infoText() string {
	var b strings.Builder
	for _, r := range sp.infoRows() {
		b.WriteString(fmt.Sprintf("%s: %s\n", r[0], r[1]))
	}
	return b.String()
}

func (sp *SystemPage) refresh() {
	sp.GetTUI().GetComponents().RefreshInfoBar()
	if sp.infoTable != nil {
		sp.populateInfo()
	}
}

func (sp *SystemPage) confirmReset() {
	msg := "Are you sure you want to reset the local SLV installation?\n\n" +
		"This removes all local profiles, environments, keys and settings. Remote profile data is not affected."
	if self := environments.GetSelf(); self != nil {
		eds, err := self.ToDefStr(true)
		if err == nil && eds != "" {
			msg += "\n\nYou have a registered self environment. Back it up before continuing:\n" + eds
		}
	}
	sp.GetTUI().ShowConfirmationWithFocus(msg, "Reset", "Cancel", func() {
		form := tview.NewForm()
		field := tview.NewInputField().SetLabel("Type YES to confirm *").SetFieldWidth(20)
		form.AddFormItem(field)
		sp.GetTUI().ShowModalForm("Reset Local SLV Installation", form, "Reset", "Cancel", func() {
			if !strings.EqualFold(strings.TrimSpace(field.GetText()), "yes") {
				sp.ShowError("Reset cancelled: type YES to confirm")
				return
			}
			if err := config.ResetAppDataDir(); err != nil {
				sp.ShowError(fmt.Sprintf("Error resetting local installation: %v", err))
				return
			}
			sp.GetTUI().GetComponents().RefreshInfoBar()
			sp.Refresh()
			sp.ShowInfo("System reset successful. Restart the TUI to clear any in-memory session state.")
		}, nil, func() {
			sp.GetTUI().GetApplication().SetFocus(sp.actionsList)
		})
	}, nil, func() {
		sp.GetTUI().GetApplication().SetFocus(sp.actionsList)
	})
}
