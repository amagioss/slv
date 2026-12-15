package theme

import (
	"fmt"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// MarkupColor converts a tcell color into a tview markup hex color string.
func MarkupColor(c tcell.Color) string {
	r, g, b := c.RGB()
	if r < 0 || g < 0 || b < 0 {
		return "#f2f2f2"
	}
	return fmt.Sprintf("#%02x%02x%02x", r, g, b)
}

// StyleForm applies the shared form styling to a tview form.
func StyleForm(f *tview.Form) {
	p := GetDefaultPalette()
	f.SetLabelColor(p.FormLabel).
		SetFieldTextColor(p.FormFieldText).
		SetFieldBackgroundColor(p.BackgroundDark).
		SetButtonBackgroundColor(p.Accent).
		SetButtonTextColor(p.TextPrimary).
		SetButtonActivatedStyle(tcell.StyleDefault.Foreground(p.TextPrimary).Background(p.AccentBright).Bold(true)).
		SetBorderColor(p.Border)
}

// StyleList applies the shared list styling.
func StyleList(l *tview.List) {
	p := GetDefaultPalette()
	l.SetMainTextColor(p.ListMainText).
		SetSecondaryTextColor(p.ListSecondaryText).
		SetShortcutColor(p.AccentBright).
		SetSelectedTextColor(p.ListSelectedText).
		SetSelectedBackgroundColor(p.ListSelectedBg).
		SetWrapAround(false).
		SetBorderColor(p.Border)
}

// StyleTable applies the shared focus/selection styling to a table.
func StyleTable(t *tview.Table) {
	p := GetDefaultPalette()
	t.SetSelectedStyle(tcell.StyleDefault.Background(p.Selection).Foreground(p.TextPrimary).Bold(true))
	t.SetBorderColor(p.Border)
}
