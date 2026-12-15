package app

import (
	"context"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	"slv.sh/slv/internal/core/config"
	"slv.sh/slv/internal/core/vaults"
	"slv.sh/slv/internal/tui/clipboard"
	"slv.sh/slv/internal/tui/components"
	"slv.sh/slv/internal/tui/core"
	"slv.sh/slv/internal/tui/interfaces"
	"slv.sh/slv/internal/tui/logo"
	"slv.sh/slv/internal/tui/motion"
	"slv.sh/slv/internal/tui/navigation"
	"slv.sh/slv/internal/tui/pages"
	"slv.sh/slv/internal/tui/pages/environments"
	"slv.sh/slv/internal/tui/pages/environments_new"
	"slv.sh/slv/internal/tui/pages/help"
	"slv.sh/slv/internal/tui/pages/mainpage"
	"slv.sh/slv/internal/tui/pages/profiles"
	"slv.sh/slv/internal/tui/pages/system"
	"slv.sh/slv/internal/tui/pages/vault_browse"
	"slv.sh/slv/internal/tui/pages/vault_edit"
	"slv.sh/slv/internal/tui/pages/vault_new"
	"slv.sh/slv/internal/tui/pages/vault_view"
	"slv.sh/slv/internal/tui/theme"
)

type modalEntry struct {
	pageName string
	restore  func()
}

// TUI represents the main TUI application
type TUI struct {
	app        *core.Application
	navigation *navigation.Navigation
	components *components.ComponentManager
	rootLayout tview.Primitive // Store root layout for splash screen transition
	modalStack []modalEntry
	modalSeq   int
}

// NewTUI creates a new TUI instance
func NewTUI() *TUI {
	themeInstance := theme.NewTheme()
	tui := &TUI{
		app: core.NewApplication(themeInstance),
	}

	tui.setup()

	return tui
}

func (t *TUI) setup() {
	// Initialize clipboard
	if err := clipboard.Init(); err != nil {
		log.Printf("Failed to initialize clipboard: %v", err)
	}

	t.app.GetTheme().ApplyTheme(t.app.GetApplication())
	t.app.GetRouter().GetPages().SetBackgroundColor(t.app.GetTheme().GetBackground())

	// Initialize components
	t.components = components.NewComponentManager(t)
	t.components.InitializeComponents()

	t.app.GetApplication().SetTitle("SLV - Terminal User Interface")
	t.setNavigator()

	// Setup pages with the router (after navigation is initialized)
	t.setupPages()

	// Set up layout manager with components
	t.app.GetLayoutManager().SetInfoBar(t.components.GetInfoBar())
	t.app.GetLayoutManager().SetContent(t.components.GetMainContent())
	t.app.GetLayoutManager().SetStatusBar(t.components.GetStatusBar())

	// Build the root layout now so it's ready when we need it
	t.rootLayout = t.app.GetLayoutManager().BuildLayout()

	// Show splash screen first, then main menu after delay
	// The splash screen will set itself as root, then transition to main menu
	t.showSplashScreen()
}

// setNavigator initializes the navigation after theme is applied
func (t *TUI) setNavigator() {
	t.navigation = navigation.NewNavigation(t)
}

// setupPages registers all page factories with the router at startup
func (t *TUI) setupPages() {
	// Register main page factory
	t.app.GetRouter().RegisterPageFactory("main", interfaces.PageFactoryFunc(func(params ...interface{}) interfaces.Page {
		tui := params[0].(interfaces.TUIInterface)
		return mainpage.NewMainPage(tui)
	}))

	// Register profiles page factory
	t.app.GetRouter().RegisterPageFactory("profiles", interfaces.PageFactoryFunc(func(params ...interface{}) interfaces.Page {
		tui := params[0].(interfaces.TUIInterface)
		return profiles.NewProfilesPage(tui)
	}))

	// Register environments page factory
	t.app.GetRouter().RegisterPageFactory("environments", interfaces.PageFactoryFunc(func(params ...interface{}) interfaces.Page {
		tui := params[0].(interfaces.TUIInterface)
		return environments.NewEnvironmentsPage(tui)
	}))

	// Register new environment page factory
	t.app.GetRouter().RegisterPageFactory("environments_new", interfaces.PageFactoryFunc(func(params ...interface{}) interfaces.Page {
		tui := params[0].(interfaces.TUIInterface)
		return environments_new.NewNewEnvironmentPage(tui)
	}))

	// Register system page factory
	t.app.GetRouter().RegisterPageFactory("system", interfaces.PageFactoryFunc(func(params ...interface{}) interfaces.Page {
		tui := params[0].(interfaces.TUIInterface)
		return system.NewSystemPage(tui)
	}))

	// Register help page factory
	t.app.GetRouter().RegisterPageFactory("help", interfaces.PageFactoryFunc(func(params ...interface{}) interfaces.Page {
		tui := params[0].(interfaces.TUIInterface)
		return help.NewHelpPage(tui)
	}))

	// Register vault browse page factory (takes directory as parameter)
	t.app.GetRouter().RegisterPageFactory("vaults_browse", interfaces.PageFactoryFunc(func(params ...interface{}) interfaces.Page {
		tui := params[0].(interfaces.TUIInterface)
		dir := params[1].(string)
		return vault_browse.NewVaultBrowsePage(tui, dir)
	}))

	// Register vault new page factory (takes directory as parameter)
	t.app.GetRouter().RegisterPageFactory("vaults_new", interfaces.PageFactoryFunc(func(params ...interface{}) interfaces.Page {
		tui := params[0].(interfaces.TUIInterface)
		dir := params[1].(string)
		return vault_new.NewVaultNewPage(tui, dir)
	}))

	// Register vault view page factory (takes vault and filepath as parameters)
	t.app.GetRouter().RegisterPageFactory("vaults_view", interfaces.PageFactoryFunc(func(params ...interface{}) interfaces.Page {
		tui := params[0].(interfaces.TUIInterface)
		var vault *vaults.Vault = nil
		if len(params) > 1 && params[1] != nil {
			vault = params[1].(*vaults.Vault)
		}
		filePath := ""
		if len(params) > 2 {
			filePath = params[2].(string)
		}
		return vault_view.NewVaultViewPage(tui, vault, filePath)
	}))

	// Register vault edit page factory (takes vault and filepath as parameters)
	t.app.GetRouter().RegisterPageFactory("vaults_edit", interfaces.PageFactoryFunc(func(params ...interface{}) interfaces.Page {
		tui := params[0].(interfaces.TUIInterface)
		var vault *vaults.Vault = nil
		if len(params) > 1 && params[1] != nil {
			vault = params[1].(*vaults.Vault)
		}
		filePath := ""
		if len(params) > 2 {
			filePath = params[2].(string)
		}
		return vault_edit.NewVaultEditPage(tui, vault, filePath)
	}))
}

// Run starts the TUI
func (t *TUI) Run() error {
	return t.app.Run()
}

// Quit exits the TUI
func (t *TUI) Quit() {
	t.app.Stop()
}

// GetApplication returns the tview application
func (t *TUI) GetApplication() *tview.Application {
	return t.app.GetApplication()
}

// GetPages returns the pages container
func (t *TUI) GetPages() *tview.Pages {
	return t.app.GetRouter().GetPages()
}

// GetTheme returns the theme
func (t *TUI) GetTheme() *theme.Theme {
	return t.app.GetTheme().(*theme.Theme)
}

// GetInfoBar returns the info bar primitive
func (t *TUI) GetInfoBar() tview.Primitive {
	return t.components.GetInfoBar()
}

// GetComponents returns the component manager
func (t *TUI) GetComponents() interfaces.ComponentManagerInterface {
	return t.components
}

// GetNavigation returns the navigation interface
func (t *TUI) GetNavigation() interfaces.NavigationInterface {
	return t.navigation
}

// GetContext returns the context
func (t *TUI) GetContext() context.Context {
	return t.app.GetContext()
}

// GetRouter returns the router
func (t *TUI) GetRouter() interfaces.RouterInterface {
	return t.app.GetRouter()
}

// openModal registers and focuses a modal page on top of the current page.
func (t *TUI) openModal(pageName string, focus tview.Primitive, restoreFocus func()) {
	prev := t.GetApplication().GetFocus()
	if restoreFocus == nil && prev != nil {
		restoreFocus = func() {
			t.GetApplication().SetFocus(prev)
		}
	}
	t.modalStack = append(t.modalStack, modalEntry{pageName: pageName, restore: restoreFocus})
	if focus != nil {
		t.GetApplication().SetFocus(focus)
	}
}

// HasOpenModal reports whether any modal is currently open.
func (t *TUI) HasOpenModal() bool {
	return len(t.modalStack) > 0
}

// CloseModal closes the top-most modal and restores focus. It returns true if
// a modal was open.
func (t *TUI) CloseModal() bool {
	if len(t.modalStack) == 0 {
		return false
	}
	top := t.modalStack[len(t.modalStack)-1]
	t.modalStack = t.modalStack[:len(t.modalStack)-1]
	t.components.GetMainContentPages().RemovePage(top.pageName)
	if top.restore != nil {
		top.restore()
	}
	return true
}

func (t *TUI) nextModalPageName(prefix string) string {
	t.modalSeq++
	return fmt.Sprintf("%s-%d", prefix, t.modalSeq)
}

// ShowError shows an error modal
func (t *TUI) ShowError(message string) {
	colors := theme.GetCurrentPalette()
	modal := tview.NewModal().
		SetText("Error: " + message + "\n\nEsc / Enter: Close").
		AddButtons([]string{"OK"})
	modal.SetBackgroundColor(colors.BackgroundDark)
	modal.SetTextColor(colors.TextPrimary)
	modal.SetBorderColor(colors.Error)
	modal.SetTitle(" Error ").SetTitleColor(colors.Error)
	pageName := t.nextModalPageName("error")
	modal.SetDoneFunc(func(int, string) {
		t.CloseModal()
	})
	modal.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEsc || event.Key() == tcell.KeyEnter {
			t.CloseModal()
			return nil
		}
		return event
	})
	t.components.GetMainContentPages().AddPage(pageName, modal, true, true)
	t.openModal(pageName, modal, nil)
	motion.SemanticBorder(t.GetApplication(), modal, modal, colors.Error)
}

// ShowInfo shows an info modal
func (t *TUI) ShowInfo(message string) {
	colors := theme.GetCurrentPalette()
	modal := tview.NewModal().
		SetText(message + "\n\nEsc / Enter: Close").
		AddButtons([]string{"OK"})
	modal.SetBackgroundColor(colors.BackgroundDark)
	modal.SetTextColor(colors.TextPrimary)
	modal.SetBorderColor(colors.Border)
	modal.SetTitle(" Information ").SetTitleColor(colors.AccentBright)
	pageName := t.nextModalPageName("info")
	modal.SetDoneFunc(func(int, string) {
		t.CloseModal()
	})
	modal.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEsc || event.Key() == tcell.KeyEnter {
			t.CloseModal()
			return nil
		}
		return event
	})
	t.components.GetMainContentPages().AddPage(pageName, modal, true, true)
	t.openModal(pageName, modal, nil)
	motion.AccentBorder(t.GetApplication(), modal, modal)
}

// ShowConfirmation shows a confirmation modal
func (t *TUI) ShowConfirmation(message string, onConfirm func(), onCancel func()) {
	t.ShowConfirmationWithFocus(message, "Yes", "Cancel", onConfirm, onCancel, nil)
}

// ShowConfirmationWithFocus shows a confirmation modal with focus restoration
func (t *TUI) ShowConfirmationWithFocus(message string, confirmButtonText string, cancelButtonText string, onConfirm func(), onCancel func(), restoreFocus func()) {
	colors := theme.GetCurrentPalette()
	isDanger := isDestructiveLabel(confirmButtonText) || isDestructiveLabel(message)
	borderColor := colors.Warning
	titleColor := colors.Warning
	title := " Confirm "
	flashColor := colors.Warning
	if isDanger {
		borderColor = colors.Error
		titleColor = colors.Error
		title = " Confirm Destructive Action "
		flashColor = colors.Error
	}
	modal := tview.NewModal().
		SetText(message + "\n\nEsc: Cancel · Tab: Switch buttons · Enter: Select").
		AddButtons([]string{cancelButtonText, confirmButtonText})
	modal.SetBackgroundColor(colors.BackgroundDark)
	modal.SetTextColor(colors.TextPrimary)
	modal.SetBorderColor(borderColor)
	modal.SetTitle(title).SetTitleColor(titleColor)
	pageName := t.nextModalPageName("confirmation")
	modal.SetDoneFunc(func(buttonIndex int, buttonLabel string) {
		t.CloseModal()
		if buttonLabel == confirmButtonText && onConfirm != nil {
			onConfirm()
		} else if buttonLabel == cancelButtonText && onCancel != nil {
			onCancel()
		}
	})
	modal.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEsc {
			t.CloseModal()
			if onCancel != nil {
				onCancel()
			}
			return nil
		}
		return event
	})
	t.components.GetMainContentPages().AddPage(pageName, modal, true, true)
	t.openModal(pageName, modal, restoreFocus)
	motion.SemanticBorder(t.GetApplication(), modal, modal, flashColor)
}

func isDestructiveLabel(text string) bool {
	lower := strings.ToLower(text)
	for _, word := range []string{"delete", "remove", "revoke", "reset", "overwrite", "purge", "destroy"} {
		if strings.Contains(lower, word) {
			return true
		}
	}
	return false
}

// ShowModalForm shows a modal form
func (t *TUI) ShowModalForm(title string, form *tview.Form, confirmButtonText string, cancelButtonText string, onConfirm func(), onCancel func(), restoreFocus func()) {
	pageName := t.nextModalPageName("modal-form")
	closeModal := func() {
		t.CloseModal()
	}
	colors := theme.GetCurrentPalette()
	theme.StyleForm(form)
	form.SetBorder(true).
		SetTitle(" " + title + " ").
		SetTitleAlign(tview.AlignCenter).
		SetTitleColor(colors.AccentBright).
		SetBorderColor(colors.Border)

	cancelBtn := func() {
		closeModal()
		if onCancel != nil {
			onCancel()
		}
	}
	confirmBtn := func() {
		closeModal()
		if onConfirm != nil {
			onConfirm()
		}
	}
	form.AddButton(cancelButtonText, cancelBtn)
	form.AddButton(confirmButtonText, confirmBtn)
	form.SetButtonsAlign(tview.AlignCenter)

	// Esc cancels the modal form and Ctrl+S submits it, regardless of the
	// focused field.
	form.SetCancelFunc(cancelBtn)
	type modalCapturable interface {
		GetInputCapture() func(*tcell.EventKey) *tcell.EventKey
		SetInputCapture(func(*tcell.EventKey) *tcell.EventKey) *tview.Box
	}
	attachShortcuts := func(p tview.Primitive) {
		c, ok := p.(modalCapturable)
		if !ok {
			return
		}
		existing := c.GetInputCapture()
		c.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
			if event == nil {
				return nil
			}
			if event.Key() == tcell.KeyCtrlS {
				confirmBtn()
				return nil
			}
			if existing != nil {
				return existing(event)
			}
			return event
		})
	}
	attachShortcuts(form)
	for i := 0; i < form.GetFormItemCount(); i++ {
		attachShortcuts(form.GetFormItem(i))
	}
	for i := 0; i < form.GetButtonCount(); i++ {
		attachShortcuts(form.GetButton(i))
	}

	hint := tview.NewTextView().
		SetDynamicColors(true).
		SetTextAlign(tview.AlignCenter).
		SetText(fmt.Sprintf("[%s]Tab[%s] Next field  [%s]Enter[%s] Next/Activate  [%s]Ctrl+S[%s] Save  [%s]Esc[%s] Cancel",
			theme.MarkupColor(colors.AccentBright), theme.MarkupColor(colors.TextMuted),
			theme.MarkupColor(colors.AccentBright), theme.MarkupColor(colors.TextMuted),
			theme.MarkupColor(colors.AccentBright), theme.MarkupColor(colors.TextMuted),
			theme.MarkupColor(colors.AccentBright), theme.MarkupColor(colors.TextMuted)))

	body := tview.NewFlex().SetDirection(tview.FlexRow)
	body.AddItem(form, 0, 1, true)
	body.AddItem(hint, 1, 0, false)

	modalContainer := tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(nil, 0, 1, false).
		AddItem(tview.NewFlex().
			SetDirection(tview.FlexColumn).
			AddItem(nil, 0, 1, false).
			AddItem(body, 0, 1, true).
			AddItem(nil, 0, 1, false),
			0, 2, true).
		AddItem(nil, 0, 1, false)

	t.components.GetMainContentPages().AddPage(pageName, modalContainer, true, true)
	t.openModal(pageName, form, restoreFocus)
	motion.AccentBorder(t.GetApplication(), form, form)
}

// ShowModal shows a generic modal with any content
func (t *TUI) ShowModal(title string, content tview.Primitive, restoreFocus func()) {
	modalContainer := tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(nil, 0, 1, false).
		AddItem(tview.NewFlex().
			SetDirection(tview.FlexColumn).
			AddItem(nil, 0, 1, false).
			AddItem(content, 0, 1, true).
			AddItem(nil, 0, 1, false),
			0, 3, true).
		AddItem(nil, 0, 1, false)

	pageName := t.nextModalPageName("modal")
	t.components.GetMainContentPages().AddPage(pageName, modalContainer, true, true)
	t.openModal(pageName, content, restoreFocus)
}

// ShowTextModal shows a scrollable text modal (press Esc to close, c to copy).
func (t *TUI) ShowTextModal(title string, text string, restoreFocus func()) {
	colors := theme.GetCurrentPalette()
	pageName := t.nextModalPageName("text-modal")

	textView := tview.NewTextView().
		SetDynamicColors(false).
		SetScrollable(true).
		SetWrap(true).
		SetWordWrap(true).
		SetText(text)
	textView.SetTextColor(colors.TextPrimary)
	textView.SetBackgroundColor(colors.Background)
	textView.SetBorder(true).
		SetTitle(" " + title + " ").
		SetTitleAlign(tview.AlignCenter).
		SetTitleColor(colors.AccentBright).
		SetBorderColor(colors.Border)
	textView.SetBackgroundColor(colors.Background)

	closeBtn := tview.NewButton("Close").SetSelectedFunc(func() {
		t.CloseModal()
	})
	closeBtn.SetLabelColor(colors.TextPrimary)
	closeBtn.SetBackgroundColor(colors.Accent)
	closeBtn.SetLabelColorActivated(colors.TextPrimary)
	closeBtn.SetBackgroundColorActivated(colors.AccentBright)

	btnRow := tview.NewFlex().
		SetDirection(tview.FlexColumn).
		AddItem(nil, 0, 1, false).
		AddItem(closeBtn, 12, 0, true).
		AddItem(nil, 0, 1, false)

	hint := tview.NewTextView().
		SetDynamicColors(true).
		SetTextAlign(tview.AlignCenter).
		SetText(fmt.Sprintf("[%s]Esc[%s] Close  [%s]Tab[%s] Switch  [%s]c[%s] Copy  [%s]↑↓/PgUp/PgDn[%s] Scroll",
			theme.MarkupColor(colors.AccentBright), theme.MarkupColor(colors.TextMuted),
			theme.MarkupColor(colors.AccentBright), theme.MarkupColor(colors.TextMuted),
			theme.MarkupColor(colors.AccentBright), theme.MarkupColor(colors.TextMuted),
			theme.MarkupColor(colors.AccentBright), theme.MarkupColor(colors.TextMuted)))

	content := tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(textView, 0, 1, true).
		AddItem(hint, 1, 0, false).
		AddItem(btnRow, 1, 0, false)

	textView.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyRune && (event.Rune() == 'c' || event.Rune() == 'C') {
			clipboard.Write(clipboard.FmtText, []byte(text))
			t.Notify("Copied to clipboard")
			return nil
		}
		if event.Key() == tcell.KeyTab {
			t.GetApplication().SetFocus(closeBtn)
			return nil
		}
		return event
	})
	closeBtn.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyBacktab {
			t.GetApplication().SetFocus(textView)
			return nil
		}
		return event
	})

	modalContainer := tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(nil, 0, 1, false).
		AddItem(tview.NewFlex().
			SetDirection(tview.FlexColumn).
			AddItem(nil, 0, 1, false).
			AddItem(content, 0, 4, true).
			AddItem(nil, 0, 1, false),
			0, 4, true).
		AddItem(nil, 0, 1, false)

	t.components.GetMainContentPages().AddPage(pageName, modalContainer, true, true)
	t.openModal(pageName, textView, restoreFocus)
	motion.AccentBorder(t.GetApplication(), textView, textView)
}

// ShowActionMenu shows a modal list of actions. Esc closes without running any action.
func (t *TUI) ShowActionMenu(title string, items []interfaces.ActionMenuItem, restoreFocus func()) {
	colors := theme.GetCurrentPalette()
	pageName := t.nextModalPageName("actions")

	list := tview.NewList()
	theme.StyleList(list)
	list.SetBorder(true).
		SetTitle(" " + title + " ").
		SetTitleAlign(tview.AlignLeft).
		SetTitleColor(colors.AccentBright).
		SetBorderColor(colors.Border)

	for _, item := range items {
		action := item.Action
		label := item.Label
		desc := item.Description
		if item.Danger {
			label = fmt.Sprintf("[%s]%s[-]", theme.MarkupColor(colors.Error), label)
		}
		list.AddItem(label, desc, 0, func() {
			t.CloseModal()
			if action != nil {
				action()
			}
		})
	}

	hint := tview.NewTextView().
		SetDynamicColors(true).
		SetTextAlign(tview.AlignCenter).
		SetText(fmt.Sprintf("[%s]↑↓[%s] Navigate  [%s]Enter[%s] Select  [%s]Esc[%s] Close",
			theme.MarkupColor(colors.AccentBright), theme.MarkupColor(colors.TextMuted),
			theme.MarkupColor(colors.AccentBright), theme.MarkupColor(colors.TextMuted),
			theme.MarkupColor(colors.AccentBright), theme.MarkupColor(colors.TextMuted)))
	body := tview.NewFlex().SetDirection(tview.FlexRow)
	body.AddItem(list, 0, 1, true)
	body.AddItem(hint, 1, 0, false)

	modalContainer := tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(nil, 0, 1, false).
		AddItem(tview.NewFlex().
			SetDirection(tview.FlexColumn).
			AddItem(nil, 0, 1, false).
			AddItem(body, 0, 3, true).
			AddItem(nil, 0, 1, false),
			0, 4, true).
		AddItem(nil, 0, 1, false)

	t.components.GetMainContentPages().AddPage(pageName, modalContainer, true, true)
	t.openModal(pageName, list, restoreFocus)
	motion.AccentBorder(t.GetApplication(), list, list)
}

// LogError logs an error
func (t *TUI) LogError(err error, showToUser bool) {
	log.Printf("TUI Error: %v", err)
	if showToUser {
		t.ShowError(err.Error())
	}
}

// CreatePageLayout creates a page layout (renamed from createPageLayout for interface)
func (t *TUI) CreatePageLayout(title string, content tview.Primitive) tview.Primitive {
	return pages.CreatePageLayout(t, title, content)
}

func (t *TUI) UpdateStatusBar(helpText string) {
	// Use the component manager to update status bar
	t.components.UpdateStatusBar(helpText)
}

func (t *TUI) ClearStatusBar() {
	// Use the component manager to clear status bar
	t.components.ClearStatusBar()
}

func (t *TUI) Notify(message string) {
	t.components.Notify(message)
}

func (t *TUI) StartBusy(label string) {
	t.components.StartBusy(label)
}

func (t *TUI) StopBusy() {
	t.components.StopBusy()
}

// showSplashScreen displays the SLV logo before showing the main menu.
func (t *TUI) showSplashScreen() {
	colors := theme.GetCurrentPalette()

	art := config.Art()
	logoGrid := logo.Parse(art)
	artLines := strings.Split(art, "\n")
	artHeight := len(artLines)
	maxWidth := 0
	for _, line := range artLines {
		if w := len([]rune(line)); w > maxWidth {
			maxWidth = w
		}
	}

	logoText := tview.NewTextView()
	if motion.Enabled() {
		logoText.SetText("")
	} else {
		logoText.SetText(logoGrid.FinalText())
	}
	logoText.SetDynamicColors(true)
	logoText.SetTextAlign(tview.AlignCenter)
	logoText.SetWrap(false)
	logoText.SetTextColor(colors.Primary)
	logoText.SetBackgroundColor(colors.Background)

	subtitleText := tview.NewTextView()
	subtitleText.SetText(fmt.Sprintf("[%s]Secure Local Vault[-]", theme.MarkupColor(colors.AccentBright)))
	subtitleText.SetDynamicColors(true)
	subtitleText.SetTextAlign(tview.AlignCenter)
	subtitleText.SetTextColor(colors.Primary)
	subtitleText.SetBackgroundColor(colors.Background)

	// Center the logo both horizontally and vertically.
	splashGrid := tview.NewGrid()
	splashGrid.SetRows(0, artHeight+2, 1, 0)
	splashGrid.SetColumns(0, maxWidth+4, 0)
	splashGrid.SetBorder(true)
	splashGrid.SetBorderColor(colors.Accent)
	splashGrid.SetBackgroundColor(colors.Background)
	splashGrid.AddItem(logoText, 1, 1, 1, 1, artHeight+2, maxWidth+4, false)
	splashGrid.AddItem(subtitleText, 2, 1, 1, 1, 1, maxWidth+4, false)

	app := t.app.GetApplication()

	// Fill the entire screen with the background color while splash is active.
	app.SetBeforeDrawFunc(func(screen tcell.Screen) bool {
		style := tcell.StyleDefault.Background(colors.Background)
		screen.Fill(' ', style)
		return false
	})

	done := make(chan struct{})
	var finishOnce sync.Once

	// finishSplash transitions from the splash screen to the main menu and
	// must run on the tview event loop goroutine.
	finishSplash := func() {
		finishOnce.Do(func() {
			close(done)
			app.SetBeforeDrawFunc(nil)
			if t.rootLayout == nil {
				t.rootLayout = t.app.GetLayoutManager().BuildLayout()
			}
			app.SetRoot(t.rootLayout, true)
			t.navigation.ShowMainMenu(false)
		})
	}

	// 1) Set splash as root
	app.SetRoot(splashGrid, true)

	// 2) Animate the two-tone logo filling in from opposite directions.
	if !motion.Enabled() {
		go func() {
			select {
			case <-done:
				return
			case <-time.After(400 * time.Millisecond):
			}
			app.QueueUpdateDraw(finishSplash)
		}()
	} else {
		go func() {
			const (
				totalFrames = 22
				frameDelay  = 28 * time.Millisecond
			)
			for frame := 1; frame <= totalFrames; frame++ {
				select {
				case <-done:
					return
				case <-time.After(frameDelay):
				}
				progress := float64(frame) / float64(totalFrames)
				frameText := logoGrid.RevealFrame(progress)
				app.QueueUpdateDraw(func() {
					logoText.SetText(frameText)
				})
			}
			// Hold briefly on the completed mark before entering the dashboard.
			select {
			case <-done:
				return
			case <-time.After(360 * time.Millisecond):
			}
			app.QueueUpdateDraw(finishSplash)
		}()
	}

	// 3) Allow any key to skip splash immediately.
	splashGrid.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		finishSplash()
		return nil
	})
}
