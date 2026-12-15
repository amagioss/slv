package theme

import (
	"os"
	"strings"

	"github.com/gdamore/tcell/v2"
)

// ColorPalette defines the color scheme for the theme
type ColorPalette struct {
	//infobar colors
	InfobarBorder   tcell.Color
	InfobarTitle    tcell.Color
	InfoTableLabel  tcell.Color
	InfoTableValue  tcell.Color
	InfobarASCIIArt tcell.Color

	// main content colors
	MainContentTitle  tcell.Color
	MainContentBorder tcell.Color

	// Primary colors
	Primary      tcell.Color
	Secondary    tcell.Color
	Accent       tcell.Color
	AccentBright tcell.Color
	AccentDim    tcell.Color

	// Background colors
	Background     tcell.Color
	BackgroundDark tcell.Color

	// Text colors
	TextPrimary   tcell.Color
	TextSecondary tcell.Color
	TextMuted     tcell.Color

	// Status colors
	Success tcell.Color
	Warning tcell.Color
	Error   tcell.Color
	Info    tcell.Color

	// Border and UI colors
	Border     tcell.Color
	BorderDark tcell.Color

	// Focus and selection
	Focus     tcell.Color
	Selection tcell.Color

	// Table and list specific colors
	TableHeader tcell.Color
	TableLabel  tcell.Color
	TableValue  tcell.Color
	TableType   tcell.Color
	TableName   tcell.Color
	TableEmail  tcell.Color
	TableKey    tcell.Color
	TableEmpty  tcell.Color
	TableMasked tcell.Color
	TableError  tcell.Color

	// Component specific colors
	ListSelectedText   tcell.Color
	ListSelectedBg     tcell.Color
	ListSecondaryText  tcell.Color
	ListMainText       tcell.Color
	FormLabel          tcell.Color
	FormFieldText      tcell.Color
	FormBorder         tcell.Color
	FormDisabledText   tcell.Color
	FormDisabledBg     tcell.Color
	FormDisabledBorder tcell.Color
}

// GetDefaultPalette returns the default color palette
func GetDefaultPalette() ColorPalette {
	return ColorPalette{

		//infobar colors
		InfobarBorder:   tcell.NewHexColor(0x5a2a35),
		InfobarTitle:    tcell.NewHexColor(0xc96a82),
		InfoTableLabel:  tcell.NewHexColor(0xc96a82),
		InfoTableValue:  tcell.Color250,
		InfobarASCIIArt: tcell.Color244,

		// Main content colors
		MainContentTitle:  tcell.Color250,
		MainContentBorder: tcell.NewHexColor(0x9d3a4f),

		// Primary colors - neutral grays with a burgundy accent
		Primary:      tcell.Color244,
		Secondary:    tcell.Color240,
		Accent:       tcell.NewHexColor(0x9d3a4f),
		AccentBright: tcell.NewHexColor(0xc96a82),
		AccentDim:    tcell.NewHexColor(0x5a2a35),

		// Background colors - sophisticated dark theme
		Background:     tcell.Color16,  // Pure black
		BackgroundDark: tcell.Color232, // Very dark gray

		// Text colors - high contrast for readability
		TextPrimary:   tcell.Color250, // Off-white
		TextSecondary: tcell.Color244, // Medium gray
		TextMuted:     tcell.Color238, // Dark gray

		// Status colors - professional and clear
		Success: tcell.Color70,  // Soft green
		Warning: tcell.Color214, // Warm yellow
		Error:   tcell.Color160, // Soft red
		Info:    tcell.Color75,  // Light blue

		// Border and UI colors
		Border:     tcell.Color240,
		BorderDark: tcell.Color232,

		// Focus and selection
		Focus:     tcell.NewHexColor(0xc96a82),
		Selection: tcell.NewHexColor(0x9d3a4f),

		// Table and list specific colors
		TableHeader: tcell.NewHexColor(0xc96a82),
		TableLabel:  tcell.Color244,
		TableValue:  tcell.Color250,
		TableType:   tcell.Color194,
		TableName:   tcell.Color195,
		TableEmail:  tcell.Color250,
		TableKey:    tcell.Color244,
		TableEmpty:  tcell.Color238,
		TableMasked: tcell.Color180,
		TableError:  tcell.Color160,

		// Component specific colors
		ListSelectedText:   tcell.Color255,
		ListSelectedBg:     tcell.NewHexColor(0x9d3a4f),
		ListSecondaryText:  tcell.Color244,
		ListMainText:       tcell.Color250,
		FormLabel:          tcell.Color244,
		FormFieldText:      tcell.Color250,
		FormBorder:         tcell.NewHexColor(0x9d3a4f),
		FormDisabledText:   tcell.Color238, // Dark gray
		FormDisabledBg:     tcell.Color16,  // Black
		FormDisabledBorder: tcell.Color238, // Dark gray
	}
}

// GetCurrentPalette returns the currently active color palette, respecting
// NO_COLOR and SLV_TUI_HIGH_CONTRAST.
func GetCurrentPalette() ColorPalette {
	if strings.TrimSpace(os.Getenv("NO_COLOR")) != "" {
		return GetNoColorPalette()
	}
	if isTruthy(os.Getenv("SLV_TUI_HIGH_CONTRAST")) {
		return GetHighContrastPalette()
	}
	return GetDefaultPalette()
}

func isTruthy(v string) bool {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "1", "true", "yes", "on":
		return true
	}
	return false
}

// GetNoColorPalette returns a grayscale palette for NO_COLOR environments.
func GetNoColorPalette() ColorPalette {
	p := GetDefaultPalette()
	white := tcell.Color255
	light := tcell.Color250
	muted := tcell.Color244
	dim := tcell.Color240
	p.Primary = light
	p.Secondary = muted
	p.Accent = white
	p.AccentBright = white
	p.AccentDim = dim
	p.Background = tcell.Color16
	p.BackgroundDark = tcell.Color232
	p.TextPrimary = white
	p.TextSecondary = light
	p.TextMuted = muted
	p.Success = white
	p.Warning = light
	p.Error = white
	p.Info = light
	p.Border = muted
	p.Focus = white
	p.Selection = muted
	p.InfobarBorder = muted
	p.InfobarTitle = white
	p.InfoTableLabel = light
	p.InfoTableValue = white
	p.MainContentTitle = white
	p.MainContentBorder = white
	p.TableHeader = white
	p.TableLabel = muted
	p.TableValue = white
	p.TableType = light
	p.TableName = white
	p.TableEmail = white
	p.TableKey = muted
	p.TableEmpty = dim
	p.TableMasked = light
	p.TableError = white
	p.ListSelectedText = tcell.Color16
	p.ListSelectedBg = white
	p.ListSecondaryText = light
	p.ListMainText = white
	p.FormLabel = light
	p.FormFieldText = white
	p.FormBorder = muted
	p.FormDisabledText = dim
	p.FormDisabledBorder = dim
	return p
}

// GetHighContrastPalette returns a brighter, higher-contrast palette.
func GetHighContrastPalette() ColorPalette {
	p := GetDefaultPalette()
	p.Background = tcell.Color16
	p.BackgroundDark = tcell.Color16
	p.TextPrimary = tcell.Color231
	p.TextSecondary = tcell.Color255
	p.TextMuted = tcell.Color250
	p.Border = tcell.Color250
	p.BorderDark = tcell.Color238
	p.Focus = tcell.NewHexColor(0xff7a96)
	p.Accent = tcell.NewHexColor(0xd44a6a)
	p.AccentBright = tcell.NewHexColor(0xff7a96)
	p.AccentDim = tcell.NewHexColor(0x7a2e3f)
	p.Selection = tcell.NewHexColor(0xb83b58)
	p.Success = tcell.Color46
	p.Warning = tcell.Color226
	p.Error = tcell.Color196
	p.Info = tcell.Color39
	p.InfobarBorder = p.AccentBright
	p.InfobarTitle = p.AccentBright
	p.InfoTableLabel = p.AccentBright
	p.MainContentBorder = p.AccentBright
	p.TableHeader = p.AccentBright
	p.TableLabel = tcell.Color255
	p.TableValue = tcell.Color231
	p.TableType = tcell.Color121
	p.TableName = tcell.Color122
	p.TableEmail = tcell.Color231
	p.TableKey = tcell.Color255
	p.TableEmpty = tcell.Color250
	p.TableMasked = tcell.Color222
	p.TableError = p.Error
	p.ListSelectedText = tcell.Color16
	p.ListSelectedBg = p.AccentBright
	p.ListSecondaryText = tcell.Color255
	p.ListMainText = tcell.Color231
	p.FormLabel = tcell.Color255
	p.FormFieldText = tcell.Color231
	p.FormBorder = p.AccentBright
	p.FormDisabledText = tcell.Color246
	return p
}
