package vault_browse

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"github.com/rivo/tview"
	"slv.sh/slv/internal/core/vaults"
	"slv.sh/slv/internal/helpers"
	"slv.sh/slv/internal/tui/interfaces"
	"slv.sh/slv/internal/tui/utils"
)

func (vbp *VaultBrowsePage) currentFocusPrimitive() tview.Primitive {
	if vbp.navigation != nil && vbp.navigation.currentFocus == 1 {
		return vbp.fileList
	}
	return vbp.directoryList
}

func (vbp *VaultBrowsePage) openActionsMenu() {
	restore := func() {
		if p := vbp.currentFocusPrimitive(); p != nil {
			vbp.GetTUI().GetApplication().SetFocus(p)
		}
	}
	items := []interfaces.ActionMenuItem{
		{
			Label:       "New vault",
			Description: "Create a vault in the currently displayed directory",
			Action: func() {
				dir := vbp.getCurrentDisplayedDirectory()
				vbp.GetTUI().GetNavigation().ShowNewVaultWithDir(dir, false)
			},
		},
		{
			Label:       "Filter vault files...",
			Description: "Filter vault files in the current directory by name",
			Action:      vbp.filterForm,
		},
		{
			Label:       "Search vaults recursively...",
			Description: "Find vault files in subdirectories",
			Action:      vbp.recursiveSearchForm,
		},
		{
			Label:       "Show vault details summary",
			Description: "List vaults with name, namespace, secret and accessor counts",
			Action:      vbp.showDetailsSummary,
		},
		{
			Label:       "Edit selected vault",
			Description: "Open the selected vault for editing",
			Action:      vbp.editSelectedVault,
		},
		{
			Label:       "Rename selected vault",
			Description: "Rename the selected vault file",
			Action:      vbp.renameSelectedVault,
		},
		{
			Label:       "Refresh",
			Description: "Rescan the current directory",
			Action:      func() { vbp.Refresh() },
		},
		{
			Label:       "Delete selected vault",
			Description: "Delete the selected vault file",
			Action:      vbp.deleteSelectedVault,
			Danger:      true,
		},
	}
	vbp.GetTUI().ShowActionMenu("Vaults — Actions", items, restore)
}

func (vbp *VaultBrowsePage) filterForm() {
	form := tview.NewForm()
	form.AddInputField("Filter", vbp.filter, 50, nil, nil)
	vbp.GetTUI().ShowModalForm("Filter Vault Files", form, "Apply", "Cancel", func() {
		vbp.filter = strings.TrimSpace(form.GetFormItem(0).(*tview.InputField).GetText())
		vbp.updateVaultFilesForDirectory(vbp.getCurrentDisplayedDirectory())
		vbp.Notify("Filter updated")
	}, func() {}, func() {
		vbp.GetTUI().GetApplication().SetFocus(vbp.fileList)
	})
}

func (vbp *VaultBrowsePage) recursiveSearchForm() {
	form := tview.NewForm()
	form.AddInputField("Directory", vbp.currentDir, 60, nil, nil)
	form.AddInputField("Filter", "", 40, nil, nil)
	vbp.GetTUI().ShowModalForm("Search Vaults Recursively", form, "Search", "Cancel", func() {
		dir := strings.TrimSpace(form.GetFormItem(0).(*tview.InputField).GetText())
		if dir == "" {
			dir = vbp.currentDir
		} else {
			dir = utils.ExpandPath(dir)
		}
		query := strings.ToLower(strings.TrimSpace(form.GetFormItem(1).(*tview.InputField).GetText()))
		vbp.showRecursiveSearchResults(dir, query)
	}, nil, func() {
		vbp.GetTUI().GetApplication().SetFocus(vbp.fileList)
	})
}

func (vbp *VaultBrowsePage) showRecursiveSearchResults(dir, query string) {
	files, err := helpers.ListVaultFiles(dir, true)
	if err != nil {
		vbp.ShowError(fmt.Sprintf("Error listing vaults: %v", err))
		return
	}
	sort.Strings(files)
	items := make([]interfaces.ActionMenuItem, 0, len(files))
	for _, rel := range files {
		if query != "" && !strings.Contains(strings.ToLower(rel), query) {
			continue
		}
		fullPath := rel
		if !filepath.IsAbs(fullPath) {
			fullPath = filepath.Join(dir, rel)
		}
		path := fullPath
		label := rel
		desc := path
		items = append(items, interfaces.ActionMenuItem{
			Label:       label,
			Description: desc,
			Action: func() {
				vault, err := vaults.Get(path)
				if err != nil {
					vbp.ShowError(fmt.Sprintf("Error loading vault: %v", err))
					return
				}
				vbp.GetTUI().GetNavigation().ShowVaultDetailsWithVault(vault, path, false)
			},
		})
	}
	if len(items) == 0 {
		vbp.ShowInfo("No vault files found matching the search.")
		return
	}
	vbp.GetTUI().ShowActionMenu(fmt.Sprintf("Recursive Vault Search (%d)", len(items)), items, func() {
		vbp.GetTUI().GetApplication().SetFocus(vbp.fileList)
	})
}

func (vbp *VaultBrowsePage) showDetailsSummary() {
	dir := vbp.getCurrentDisplayedDirectory()
	files := vbp.getVaultFilesFromDirectory(dir)
	if len(files) == 0 {
		vbp.ShowInfo("No vaults found in the current directory.")
		return
	}
	var b strings.Builder
	b.WriteString(fmt.Sprintf("Vaults in %s (%d)\n\n", dir, len(files)))
	for _, f := range files {
		fullPath := f.Path
		vault, err := vaults.Get(fullPath)
		if err != nil {
			b.WriteString(fmt.Sprintf("%s\n  error: %v\n\n", f.Name, err))
			continue
		}
		accessors, _ := vault.ListAccessors()
		namespace := vault.Namespace
		if namespace == "" {
			namespace = "-"
		}
		name := vault.Name
		if name == "" {
			name = "-"
		}
		accessible := "no"
		if f.IsAccessible {
			accessible = "yes"
		}
		b.WriteString(fmt.Sprintf("%s\n  Name: %s | Namespace: %s | Secrets: %d | Accessors: %d | Accessible: %s\n\n",
			f.Name, name, namespace, len(vault.GetItemNames()), len(accessors), accessible))
	}
	vbp.GetTUI().ShowTextModal("Vault Details Summary", b.String(), func() {
		vbp.GetTUI().GetApplication().SetFocus(vbp.fileList)
	})
}
