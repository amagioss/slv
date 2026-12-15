package profiles

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	"slv.sh/slv/internal/core/profiles"
	"slv.sh/slv/internal/tui/clipboard"
	"slv.sh/slv/internal/tui/interfaces"
	"slv.sh/slv/internal/tui/pages"
	"slv.sh/slv/internal/tui/theme"
)

// ProfilesPage handles profile management in the TUI.
type ProfilesPage struct {
	pages.BasePage

	profileList  *tview.List
	detailsTable *tview.Table
	profiles     []string
	active       string
	filter       string

	navigation *FormNavigation
	mainFlex   *tview.Flex
}

func NewProfilesPage(tui interfaces.TUIInterface) *ProfilesPage {
	pp := &ProfilesPage{
		BasePage: *pages.NewBasePage(tui, "Profiles"),
	}
	pp.mainFlex = pp.createMainSection()
	pp.navigation = (&FormNavigation{}).NewFormNavigation(pp)
	pp.navigation.SetupNavigation()
	pp.reload()
	return pp
}

func (pp *ProfilesPage) Create() tview.Primitive {
	pp.SetTitle("Profiles")
	return pp.CreateLayout(pp.mainFlex)
}

func (pp *ProfilesPage) Refresh() {
	pp.reload()
	pp.navigation.updateHelpText()
}

func (pp *ProfilesPage) SaveNavigationState()  {}
func (pp *ProfilesPage) ClearNavigationState() {}

func (pp *ProfilesPage) RestoreNavigationState() {
	if pp.navigation != nil {
		pp.GetTUI().GetApplication().SetFocus(pp.profileList)
		pp.navigation.updateHelpText()
	}
}

func (pp *ProfilesPage) HandleInput(event *tcell.EventKey) *tcell.EventKey { return event }
func (pp *ProfilesPage) GetTitle() string                                  { return pp.BasePage.GetTitle() }

func (pp *ProfilesPage) createMainSection() *tview.Flex {
	colors := theme.GetCurrentPalette()

	pp.profileList = tview.NewList()
	pp.profileList.SetBorder(true).
		SetTitle("Profiles").
		SetTitleAlign(tview.AlignLeft).
		SetTitleColor(colors.AccentBright).
		SetBorderColor(colors.Border)
	pp.profileList.SetSelectedTextColor(colors.ListSelectedText).
		SetSelectedBackgroundColor(colors.ListSelectedBg).
		SetSecondaryTextColor(colors.ListSecondaryText).
		SetMainTextColor(colors.ListMainText).
		SetShortcutColor(colors.AccentBright).
		SetWrapAround(false)
	pp.profileList.SetChangedFunc(func(index int, _ string, _ string, _ rune) {
		pp.updateDetails(index)
	})
	pp.profileList.SetSelectedFunc(func(index int, _ string, _ string, _ rune) {
		pp.activateSelected()
	})

	pp.detailsTable = tview.NewTable()
	pp.detailsTable.SetBorder(true).
		SetTitle("Profile Details").
		SetTitleAlign(tview.AlignLeft).
		SetTitleColor(colors.AccentBright).
		SetBorderColor(colors.Border)
	pp.detailsTable.SetSelectable(false, false)

	content := tview.NewFlex().
		SetDirection(tview.FlexColumn).
		AddItem(pp.profileList, 0, 2, true).
		AddItem(pp.detailsTable, 0, 3, false)

	return tview.NewFlex().SetDirection(tview.FlexRow).AddItem(content, 0, 1, true)
}

func (pp *ProfilesPage) selected() string {
	if len(pp.profiles) == 0 {
		return ""
	}
	idx := pp.profileList.GetCurrentItem()
	if idx < 0 || idx >= len(pp.profiles) {
		return ""
	}
	return pp.profiles[idx]
}

func (pp *ProfilesPage) reload() {
	names, err := profiles.List()
	if err != nil {
		pp.profileList.Clear()
		pp.profileList.AddItem("Error listing profiles", err.Error(), 0, nil)
		return
	}
	sort.Strings(names)
	if filter := strings.ToLower(strings.TrimSpace(pp.filter)); filter != "" {
		filtered := make([]string, 0, len(names))
		for _, name := range names {
			if strings.Contains(strings.ToLower(name), filter) {
				filtered = append(filtered, name)
			}
		}
		names = filtered
	}
	pp.profiles = names
	title := "Profiles"
	if pp.filter != "" {
		title += " [filter: " + pp.filter + "]"
	}
	pp.profileList.SetTitle(title)
	pp.active = ""
	if active, err := profiles.GetActiveProfileName(); err == nil {
		pp.active = active
	}
	idx := pp.profileList.GetCurrentItem()
	pp.profileList.Clear()
	if len(names) == 0 {
		pp.profileList.AddItem("No profiles found", "Press a to create one from a git or http remote", 0, nil)
		pp.updateDetails(-1)
		return
	}
	for _, name := range names {
		display := name
		desc := "Press Enter to activate"
		if name == pp.active {
			display = "★ " + name
			desc = "Active profile"
		}
		pp.profileList.AddItem(display, desc, 0, nil)
	}
	if idx >= 0 && idx < len(names) {
		pp.profileList.SetCurrentItem(idx)
		pp.updateDetails(idx)
	} else {
		pp.profileList.SetCurrentItem(0)
		pp.updateDetails(0)
	}
}

func (pp *ProfilesPage) updateDetails(index int) {
	colors := theme.GetCurrentPalette()
	pp.detailsTable.Clear()
	pp.detailsTable.SetCell(0, 0, tview.NewTableCell("Property").
		SetTextColor(colors.TableHeader).SetAlign(tview.AlignLeft).SetMaxWidth(22))
	pp.detailsTable.SetCell(0, 1, tview.NewTableCell("Value").
		SetTextColor(colors.TableHeader).SetAlign(tview.AlignLeft))
	if index < 0 || index >= len(pp.profiles) {
		pp.detailsTable.SetCell(1, 0, tview.NewTableCell("No profile selected").
			SetTextColor(colors.TableEmpty))
		return
	}
	name := pp.profiles[index]
	status := "Inactive"
	if name == pp.active {
		status = "Active"
	}
	addRow := func(row int, label, value string) {
		pp.detailsTable.SetCell(row, 0, tview.NewTableCell(label).
			SetTextColor(colors.TableLabel).SetMaxWidth(22))
		pp.detailsTable.SetCell(row, 1, tview.NewTableCell(value).
			SetTextColor(colors.TableValue).SetExpansion(1))
	}
	addRow(1, "Name", name)
	addRow(2, "Status", status)
	addRow(3, "Total Profiles", fmt.Sprintf("%d", len(pp.profiles)))
	addRow(4, "Local Data", "Stored under the SLV app data directory")
}

func (pp *ProfilesPage) activateSelected() {
	name := pp.selected()
	if name == "" {
		return
	}
	if err := profiles.SetActiveProfile(name); err != nil {
		pp.ShowError(err.Error())
		return
	}
	pp.GetTUI().GetComponents().RefreshInfoBar()
	pp.Notify(fmt.Sprintf("Activated profile: %s", name))
	pp.reload()
}

func (pp *ProfilesPage) deleteSelected() {
	name := pp.selected()
	if name == "" {
		pp.ShowError("No profile selected")
		return
	}
	pp.GetTUI().ShowConfirmationWithFocus(
		fmt.Sprintf("Are you sure you want to delete profile '%s'?\n\nThis removes the local profile data. Remote data is not affected.", name),
		"Delete", "Cancel",
		func() {
			if err := profiles.Delete(name); err != nil {
				pp.ShowError(err.Error())
				return
			}
			pp.GetTUI().GetComponents().RefreshInfoBar()
			pp.Notify(fmt.Sprintf("Deleted profile: %s", name))
			pp.reload()
		},
		nil,
		func() {
			pp.GetTUI().GetApplication().SetFocus(pp.profileList)
		},
	)
}

func (pp *ProfilesPage) syncActive() {
	if pp.active == "" {
		pp.ShowError("No active profile set")
		return
	}
	active := pp.active
	pp.StartBusy(fmt.Sprintf("Syncing profile %s...", active))
	go func() {
		err := func() error {
			profile, err := profiles.GetActiveProfile()
			if err != nil {
				return err
			}
			return profile.Pull()
		}()
		pp.GetTUI().GetApplication().QueueUpdateDraw(func() {
			pp.StopBusy()
			if err != nil {
				pp.ShowError(fmt.Sprintf("Error syncing profile: %v", err))
				return
			}
			pp.Notify(fmt.Sprintf("Profile %s synced successfully", active))
			pp.reload()
		})
	}()
}

func (pp *ProfilesPage) actionsMenu() {
	restore := func() {
		pp.GetTUI().GetApplication().SetFocus(pp.profileList)
	}
	remoteTypes := profiles.ListRemoteNames()
	sort.Strings(remoteTypes)
	items := make([]interfaces.ActionMenuItem, 0, len(remoteTypes)+4)
	for _, rt := range remoteTypes {
		remoteType := rt
		items = append(items, interfaces.ActionMenuItem{
			Label:       "New " + remoteType + " profile",
			Description: "Set up a new profile backed by a " + remoteType + " remote",
			Action:      func() { pp.showNewProfileForm(remoteType) },
		})
	}
	items = append(items,
		interfaces.ActionMenuItem{Label: "Sync active profile", Description: "Pull latest changes from remote", Action: pp.syncActive},
		interfaces.ActionMenuItem{Label: "Refresh", Description: "Reload the profile list", Action: func() {
			pp.reload()
			pp.Notify("Refreshed profiles")
		}},
		interfaces.ActionMenuItem{Label: "Delete selected profile", Description: "Remove the selected local profile", Action: pp.deleteSelected, Danger: true},
	)
	pp.GetTUI().ShowActionMenu("Profiles — Actions", items, restore)
}

func (pp *ProfilesPage) newProfileMenu() {
	remoteTypes := profiles.ListRemoteNames()
	sort.Strings(remoteTypes)
	items := make([]interfaces.ActionMenuItem, 0, len(remoteTypes))
	for _, rt := range remoteTypes {
		remoteType := rt
		items = append(items, interfaces.ActionMenuItem{
			Label:       fmt.Sprintf("New %s profile", remoteType),
			Description: "Set up a new profile backed by a " + remoteType + " remote",
			Action:      func() { pp.showNewProfileForm(remoteType) },
		})
	}
	pp.GetTUI().ShowActionMenu("New Profile — Select Remote Type", items, func() {
		pp.GetTUI().GetApplication().SetFocus(pp.profileList)
	})
}

func (pp *ProfilesPage) showNewProfileForm(remoteType string) {
	remoteArgs := profiles.GetRemoteTypeArgs(remoteType)
	form := tview.NewForm()
	form.AddInputField("Name *", "", 40, nil, nil)
	form.AddCheckbox("Read-only", false, nil)
	form.AddInputField("Sync Interval", "1h", 20, nil, nil)
	argFields := make([]*tview.InputField, len(remoteArgs))
	for i, arg := range remoteArgs {
		label := arg.Name()
		if arg.Required() {
			label += " *"
		}
		form.AddInputField(label, "", 50, nil, nil)
		field := form.GetFormItem(form.GetFormItemCount() - 1).(*tview.InputField)
		if arg.Sensitive() {
			field.SetMaskCharacter('*')
		}
		argFields[i] = field
	}
	// Attach paste handler to all input fields
	for i := 0; i < form.GetFormItemCount(); i++ {
		if field, ok := form.GetFormItem(i).(*tview.InputField); ok {
			attachPaste(field)
		}
	}

	pp.GetTUI().ShowModalForm(fmt.Sprintf("New %s Profile", remoteType), form, "Create", "Cancel", func() {
		name := strings.TrimSpace(form.GetFormItem(0).(*tview.InputField).GetText())
		if name == "" {
			pp.ShowError("Profile name is required")
			return
		}
		readOnly := form.GetFormItem(1).(*tview.Checkbox).IsChecked()
		intervalStr := strings.TrimSpace(form.GetFormItem(2).(*tview.InputField).GetText())
		interval := time.Hour
		if intervalStr != "" {
			parsed, err := time.ParseDuration(intervalStr)
			if err != nil {
				pp.ShowError(fmt.Sprintf("Invalid sync interval: %v", err))
				return
			}
			interval = parsed
		}
		remoteConfig := make(map[string]string)
		for i, arg := range remoteArgs {
			value := strings.TrimSpace(argFields[i].GetText())
			if arg.Required() && value == "" {
				pp.ShowError(fmt.Sprintf("%s is required", arg.Name()))
				return
			}
			if value != "" {
				remoteConfig[arg.Name()] = value
			}
		}
		pp.StartBusy(fmt.Sprintf("Creating %s profile %s...", remoteType, name))
		go func() {
			err := profiles.New(name, remoteType, readOnly, interval, remoteConfig)
			pp.GetTUI().GetApplication().QueueUpdateDraw(func() {
				pp.StopBusy()
				if err != nil {
					pp.ShowError(fmt.Sprintf("Error creating profile: %v", err))
					return
				}
				pp.GetTUI().GetComponents().RefreshInfoBar()
				pp.Notify(fmt.Sprintf("Created profile: %s", name))
				pp.reload()
				pp.GetTUI().GetApplication().SetFocus(pp.profileList)
			})
		}()
	}, nil, func() {
		pp.GetTUI().GetApplication().SetFocus(pp.profileList)
	})
}

func (pp *ProfilesPage) filterForm() {
	form := tview.NewForm()
	field := tview.NewInputField().SetLabel("Filter").SetText(pp.filter).SetFieldWidth(40)
	form.AddFormItem(field)
	pp.GetTUI().ShowModalForm("Filter Profiles", form, "Apply", "Cancel", func() {
		pp.filter = strings.TrimSpace(field.GetText())
		pp.reload()
		pp.Notify("Profile filter updated")
	}, nil, func() {
		pp.GetTUI().GetApplication().SetFocus(pp.profileList)
	})
}

func (pp *ProfilesPage) copySelected() {
	name := pp.selected()
	if name == "" {
		return
	}
	clipboard.Write(clipboard.FmtText, []byte(name))
	pp.Notify(fmt.Sprintf("Copied profile name: %s", name))
}

// attachPaste adds Ctrl+V paste support to an input field.
func attachPaste(field *tview.InputField) {
	existing := field.GetInputCapture()
	field.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyCtrlV {
			data := clipboard.Read(clipboard.FmtText)
			if len(data) > 0 {
				field.SetText(field.GetText() + string(data))
			}
			return nil
		}
		if existing != nil {
			return existing(event)
		}
		return event
	})
}
