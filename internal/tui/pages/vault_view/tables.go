package vault_view

import (
	"fmt"
	"sort"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	"slv.sh/slv/internal/core/environments"
	"slv.sh/slv/internal/core/profiles"
	"slv.sh/slv/internal/tui/theme"
)

func (vvp *VaultViewPage) createVaultDetailsTable() tview.Primitive {
	colors := theme.GetCurrentPalette()
	table := tview.NewTable()
	table.SetBorder(true).SetTitle("Metadata").SetTitleAlign(tview.AlignLeft).SetTitleColor(colors.AccentBright).SetBorderColor(colors.Border)
	table.SetFixed(1, 0) // Fix the first row (header) and no columns

	// Set headers (non-selectable) with fixed width for first column
	table.SetCell(0, 0, tview.NewTableCell("Property").SetTextColor(colors.TableHeader).SetAlign(tview.AlignLeft).SetSelectable(false).SetMaxWidth(20))
	table.SetCell(0, 1, tview.NewTableCell("Value").SetTextColor(colors.TableHeader).SetAlign(tview.AlignLeft).SetSelectable(false))

	// Add vault details
	row := 1
	table.SetCell(row, 0, tview.NewTableCell("Vault Path").SetTextColor(colors.TableLabel).SetMaxWidth(20))
	table.SetCell(row, 1, tview.NewTableCell(vvp.filePath).SetTextColor(colors.TableValue))
	row++

	table.SetCell(row, 0, tview.NewTableCell("Vault Name").SetTextColor(colors.TableLabel).SetMaxWidth(20))
	table.SetCell(row, 1, tview.NewTableCell(vvp.vault.ObjectMeta.Name).SetTextColor(colors.TableValue))
	row++

	if vvp.vault.ObjectMeta.Namespace != "" {
		table.SetCell(row, 0, tview.NewTableCell("Namespace").SetTextColor(colors.TableLabel).SetMaxWidth(20))
		table.SetCell(row, 1, tview.NewTableCell(vvp.vault.ObjectMeta.Namespace).SetTextColor(colors.TableValue))
		row++
	} else {
		table.SetCell(row, 0, tview.NewTableCell("Namespace").SetTextColor(colors.TableLabel).SetMaxWidth(20))
		table.SetCell(row, 1, tview.NewTableCell("-").SetTextColor(colors.TextMuted))
		row++
	}
	statusText := "Unlocked"
	statusColor := colors.Success
	if vvp.vault.IsLocked() {
		statusText = "Locked (press l to unlock)"
		statusColor = colors.Warning
	}
	table.SetCell(row, 0, tview.NewTableCell("Status").SetTextColor(colors.TableLabel).SetMaxWidth(20))
	table.SetCell(row, 1, tview.NewTableCell(statusText).SetTextColor(statusColor))
	row++

	table.SetCell(row, 0, tview.NewTableCell("Public Key").SetTextColor(colors.TableLabel).SetMaxWidth(20))
	table.SetCell(row, 1, tview.NewTableCell(vvp.vault.Spec.Config.PublicKey).SetTextColor(colors.TableValue))
	row++

	table.SetCell(row, 0, tview.NewTableCell("Number of Accessors").SetTextColor(colors.TableLabel).SetMaxWidth(20))
	table.SetCell(row, 1, tview.NewTableCell(fmt.Sprintf("%d", len(vvp.vault.Spec.Config.WrappedKeys))).SetTextColor(colors.TableValue))
	row++
	// Make table focusable for scrolling with custom selection colors
	table.SetSelectable(true, false) // Vault details table is initially selectable
	table.SetSelectedStyle(tcell.StyleDefault.Background(colors.Selection).Foreground(colors.TextPrimary).Bold(true))

	vvp.vaultDetailsTable = table
	return table
}

func (vvp *VaultViewPage) createAccessorsTable() tview.Primitive {
	colors := theme.GetCurrentPalette()
	table := tview.NewTable()
	table.SetBorder(true).SetTitle("Access").SetTitleAlign(tview.AlignLeft).SetTitleColor(colors.AccentBright).SetBorderColor(colors.Border)
	table.SetFixed(1, 0) // Fix the first row (header) and no columns

	// Set headers (non-selectable) with fixed column widths
	table.SetCell(0, 0, tview.NewTableCell("Type").SetTextColor(colors.TableHeader).SetAlign(tview.AlignLeft).SetSelectable(false).SetMaxWidth(8))
	table.SetCell(0, 1, tview.NewTableCell("Name").SetTextColor(colors.TableHeader).SetAlign(tview.AlignLeft).SetSelectable(false).SetMaxWidth(30))
	table.SetCell(0, 2, tview.NewTableCell("Email").SetTextColor(colors.TableHeader).SetAlign(tview.AlignLeft).SetSelectable(false).SetMaxWidth(30))
	table.SetCell(0, 3, tview.NewTableCell("Public Key").SetTextColor(colors.TableHeader).SetAlign(tview.AlignLeft).SetSelectable(false))

	accessors, err := vvp.vault.ListAccessors()
	if err != nil || len(accessors) == 0 {
		cell := tview.NewTableCell("No accessors found — press e to edit vault access").SetTextColor(colors.TableEmpty).SetAlign(tview.AlignLeft)
		table.SetCell(1, 0, cell)
		table.SetCell(1, 1, tview.NewTableCell("").SetTextColor(colors.TableEmpty))
		table.SetCell(1, 2, tview.NewTableCell("").SetTextColor(colors.TableEmpty))
		table.SetCell(1, 3, tview.NewTableCell("").SetTextColor(colors.TableEmpty))
		vvp.accessorsTable = table
		return table
	}

	// Get profile and environment information
	profile, _ := profiles.GetActiveProfile()
	var root *environments.Environment
	if profile != nil {
		root, _ = profile.GetRoot()
	}
	self := environments.GetSelf()

	row := 1
	for _, accessor := range accessors {
		accessorPubKey, err := accessor.String()
		if err != nil {
			continue
		}

		// Determine accessor type and name
		var accessorType, accessorName, accessorEmail string
		if self != nil && self.PublicKey == accessorPubKey {
			accessorType = "Self"
			accessorName = self.Name
			accessorEmail = self.Email
		} else if root != nil && root.PublicKey == accessorPubKey {
			accessorType = "Root"
			accessorName = root.Name
			accessorEmail = root.Email
		} else if profile != nil {
			if env, _ := profile.GetEnv(accessorPubKey); env != nil {
				if env.EnvType == environments.USER {
					accessorType = "User"
				} else {
					accessorType = "Service"
				}
				accessorName = env.Name
				accessorEmail = env.Email
			} else {
				accessorType = "Unknown"
				accessorName = ""
				accessorEmail = ""
			}
		} else {
			accessorType = "Unknown"
			accessorName = ""
			accessorEmail = ""
		}

		typeColor := colors.TableType
		switch accessorType {
		case "Self":
			typeColor = colors.Success
		case "Root":
			typeColor = colors.AccentBright
		case "User":
			typeColor = colors.Info
		case "Service":
			typeColor = colors.TableType
		case "Unknown":
			typeColor = colors.Warning
		}
		table.SetCell(row, 0, tview.NewTableCell(accessorType).SetTextColor(typeColor).SetMaxWidth(8))
		table.SetCell(row, 1, tview.NewTableCell(accessorName).SetTextColor(colors.TableName).SetMaxWidth(30))
		table.SetCell(row, 2, tview.NewTableCell(accessorEmail).SetTextColor(colors.TableEmail).SetMaxWidth(30))
		table.SetCell(row, 3, tview.NewTableCell(accessorPubKey).SetTextColor(colors.TableKey))
		row++
	}

	// Make table focusable for scrolling with custom selection colors
	table.SetSelectable(false, false) // Initially not selectable
	table.SetSelectedStyle(tcell.StyleDefault.Background(colors.Selection).Foreground(colors.TextPrimary).Bold(true))

	vvp.accessorsTable = table
	return table
}

func (vvp *VaultViewPage) createVaultItemsTable() tview.Primitive {
	colors := theme.GetCurrentPalette()
	table := tview.NewTable()
	table.SetBorder(true).SetTitle("Items").SetTitleAlign(tview.AlignLeft).SetTitleColor(colors.AccentBright).SetBorderColor(colors.Border)
	table.SetFixed(1, 0) // Fix the first row (header) and no columns

	// Set headers (non-selectable) with fixed column widths
	table.SetCell(0, 0, tview.NewTableCell("Name").SetTextColor(colors.TableHeader).SetAlign(tview.AlignLeft).SetSelectable(false).SetMaxWidth(40))
	table.SetCell(0, 1, tview.NewTableCell("Type").SetTextColor(colors.TableHeader).SetAlign(tview.AlignLeft).SetSelectable(false).SetMaxWidth(12))
	table.SetCell(0, 2, tview.NewTableCell("Value").SetTextColor(colors.TableHeader).SetAlign(tview.AlignLeft).SetSelectable(false))

	itemNames := vvp.vault.GetItemNames()
	if vvp.itemFilter != "" {
		filterLower := strings.ToLower(vvp.itemFilter)
		filtered := make([]string, 0, len(itemNames))
		for _, name := range itemNames {
			if strings.Contains(strings.ToLower(name), filterLower) {
				filtered = append(filtered, name)
			}
		}
		itemNames = filtered
		table.SetTitle("Items [filter: " + vvp.itemFilter + "]")
	}
	if len(itemNames) == 0 {
		msg := "No items found — press a to add a secret"
		if vvp.itemFilter != "" {
			msg = "No matching secrets — press / to change filter"
		}
		table.SetCell(1, 0, tview.NewTableCell(msg).SetTextColor(colors.TableEmpty).SetAlign(tview.AlignLeft))
		table.SetCell(1, 1, tview.NewTableCell("").SetTextColor(colors.TableEmpty))
		table.SetCell(1, 2, tview.NewTableCell("").SetTextColor(colors.TableEmpty))
		vvp.itemsTable = table
		return table
	}

	// Sort item names for consistent display order
	sort.Strings(itemNames)

	row := 1
	var encryptedStatus string
	for _, name := range itemNames {
		table.SetCell(row, 0, tview.NewTableCell(name).SetTextColor(colors.TableName).SetMaxWidth(25))
		item, err := vvp.vault.Get(name)
		if err == nil {
			encryptedStatus = "Secret"
			if item.IsPlaintext() {
				encryptedStatus = "Plaintext"
			}
		}
		// Determine if we should show the value
		showValue := !vvp.vault.IsLocked()
		if err == nil && item.IsPlaintext() {
			showValue = true
		}

		if showValue {
			// Vault is unlocked OR item is plaintext - show actual item details
			if err == nil {
				typeColor := colors.AccentBright
				if encryptedStatus == "Plaintext" {
					typeColor = colors.TableType
				}
				table.SetCell(row, 1, tview.NewTableCell(encryptedStatus).SetTextColor(typeColor).SetMaxWidth(12))

				value, err := item.ValueString()
				if err != nil {
					value = "Error loading value"
				}
				table.SetCell(row, 2, tview.NewTableCell(value).SetTextColor(colors.TableValue))
			} else {
				table.SetCell(row, 1, tview.NewTableCell("Error").SetTextColor(colors.TableError).SetMaxWidth(12))
				table.SetCell(row, 2, tview.NewTableCell("Error loading item").SetTextColor(colors.TableError))
			}
		} else {
			// Vault is locked AND item is secret - show masked value
			table.SetCell(row, 1, tview.NewTableCell(encryptedStatus).SetTextColor(colors.AccentBright).SetMaxWidth(12))
			table.SetCell(row, 2, tview.NewTableCell("••••••••").SetTextColor(colors.TableMasked))
		}
		row++
	}

	// Make table focusable for scrolling with custom selection colors
	table.SetSelectable(false, false) // Initially not selectable
	table.SetSelectedStyle(tcell.StyleDefault.Background(colors.Selection).Foreground(colors.TextPrimary).Bold(true))

	vvp.itemsTable = table
	return table
}
