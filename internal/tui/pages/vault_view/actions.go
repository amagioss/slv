package vault_view

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"sort"
	"strings"
	"time"

	"github.com/rivo/tview"
	"gopkg.in/yaml.v3"
	"slv.sh/slv/internal/core/config"
	"slv.sh/slv/internal/core/crypto"
	"slv.sh/slv/internal/core/session"
	"slv.sh/slv/internal/tui/interfaces"
	"slv.sh/slv/internal/tui/utils"
)

func (vvp *VaultViewPage) currentFocusPrimitive() tview.Primitive {
	if vvp.navigation != nil && vvp.navigation.currentFocus >= 0 && vvp.navigation.currentFocus < len(vvp.navigation.focusGroup) {
		return vvp.navigation.focusGroup[vvp.navigation.currentFocus]
	}
	return vvp.itemsTable
}

func (vvp *VaultViewPage) restoreFocusFn() func() {
	return func() {
		if p := vvp.currentFocusPrimitive(); p != nil {
			vvp.GetTUI().GetApplication().SetFocus(p)
		}
	}
}

func (vvp *VaultViewPage) showFilterItemsForm() {
	form := tview.NewForm()
	field := tview.NewInputField().SetLabel("Filter").SetText(vvp.itemFilter).SetFieldWidth(40)
	form.AddFormItem(field)
	vvp.GetTUI().ShowModalForm("Filter Secrets", form, "Apply", "Cancel", func() {
		vvp.itemFilter = strings.TrimSpace(field.GetText())
		vvp.SaveNavigationState()
		vvp.GetTUI().GetNavigation().ShowVaultDetailsWithVault(vvp.vault, vvp.filePath, true)
	}, nil, vvp.restoreFocusFn())
}

func (vvp *VaultViewPage) showActionsMenu() {
	lockLabel := "Lock vault"
	if vvp.vault != nil && vvp.vault.IsLocked() {
		lockLabel = "Unlock vault"
	}
	items := []interfaces.ActionMenuItem{
		{Label: "Add secret...", Description: "Add a new secret to this vault", Action: func() {
			if vvp.navigation != nil {
				vvp.navigation.showAddItemModal()
			}
		}},
		{Label: "Import secrets from file", Description: "Import YAML / JSON / .env secrets into this vault", Action: vvp.showImportForm},
		{Label: "Export vault", Description: "Export secrets as JSON / YAML / env", Action: vvp.showExportForm},
		{Label: "Export selected secret", Description: "Export the selected item as JSON / YAML / env", Action: vvp.showExportItemForm},
		{Label: "Edit vault metadata & access", Description: "Open the vault edit page for metadata and access", Action: func() {
			vvp.SaveNavigationState()
			vvp.GetTUI().GetNavigation().ShowVaultEditWithVault(vvp.vault, vvp.filePath, false)
		}},
		{Label: "Update vault metadata", Description: "Edit name, namespace and K8s secret type", Action: vvp.showUpdateMetadataForm},
		{Label: "Transform from K8s Secret file", Description: "Convert a Kubernetes Secret file into this vault", Action: vvp.showK8sSecretForm},
		{Label: "Reference file into vault (ref)", Description: "Move file values into the vault and replace them with references", Action: vvp.showRefForm},
		{Label: "Dereference file from vault (deref)", Description: "Replace SLV references in a file with actual secret values", Action: vvp.showDerefForm},
		{Label: "Run command with secrets (run)", Description: "Run a command or shell with vault secrets as env vars", Action: vvp.showRunForm},
		{Label: "Grant access via Kubernetes...", Description: "Share vault with the Kubernetes environment key (PQ or ECC)", Action: vvp.showGrantK8sForm},
		{Label: lockLabel, Description: "Toggle vault lock state", Action: func() {
			if vvp.vault == nil || vvp.filePath == "" {
				return
			}
			if vvp.vault.IsLocked() {
				vvp.unlockVault()
			} else {
				vvp.lockVault()
			}
			if vvp.navigation != nil {
				vvp.navigation.setupHelpTexts()
				vvp.navigation.updateHelpText()
			}
		}},
		{Label: "Reload vault", Description: "Reload vault contents from disk", Action: vvp.reloadVault},
		{Label: "Delete selected secret", Description: "Delete the selected secret from this vault", Danger: true, Action: vvp.removeSecretItem},
	}
	vvp.GetTUI().ShowActionMenu("Vault Actions", items, vvp.restoreFocusFn())
}

func (vvp *VaultViewPage) showImportForm() {
	form := tview.NewForm()
	form.AddInputField("File *", "", 60, nil, nil)
	form.AddCheckbox("Overwrite existing secrets", false, nil)
	if field, ok := form.GetFormItem(0).(*tview.InputField); ok {
		utils.AttachPasteHandler(field)
	}
	vvp.GetTUI().ShowModalForm("Import Secrets", form, "Import", "Cancel", func() {
		path := utils.ExpandPath(form.GetFormItem(0).(*tview.InputField).GetText())
		if path == "" {
			vvp.ShowError("File path is required")
			return
		}
		data, err := os.ReadFile(path)
		if err != nil {
			vvp.ShowError(fmt.Sprintf("Error reading file: %v", err))
			return
		}
		force := form.GetFormItem(1).(*tview.Checkbox).IsChecked()
		if err := vvp.vault.Import(data, force, true); err != nil {
			vvp.ShowError(fmt.Sprintf("Error importing secrets: %v", err))
			return
		}
		vvp.Notify(fmt.Sprintf("Imported secrets from %s", path))
		vvp.reloadVault()
	}, nil, vvp.restoreFocusFn())
}

type exportItem struct {
	Value       string `json:"value,omitempty" yaml:"value,omitempty"`
	IsPlaintext bool   `json:"isPlaintext,omitempty" yaml:"isPlaintext,omitempty"`
	EncryptedAt string `json:"encryptedAt,omitempty" yaml:"encryptedAt,omitempty"`
	Hash        string `json:"hash,omitempty" yaml:"hash,omitempty"`
}

func (vvp *VaultViewPage) buildExport(format string, encodeBase64, withMetadata bool, onlyItem string) (string, error) {
	if vvp.vault == nil {
		return "", errors.New("vault not loaded")
	}
	names := vvp.vault.GetItemNames()
	if onlyItem != "" {
		names = []string{onlyItem}
	}
	sort.Strings(names)
	for _, name := range names {
		item, err := vvp.vault.Get(name)
		if err == nil && !item.IsPlaintext() && vvp.vault.IsLocked() {
			return "", errors.New("cannot export encrypted secrets while the vault is locked. Press l to unlock it first.")
		}
	}
	dataMap := make(map[string]any, len(names))
	plainValues := make(map[string]string, len(names))
	for _, name := range names {
		item, err := vvp.vault.Get(name)
		if err != nil {
			return "", err
		}
		value, err := item.ValueString()
		if err != nil {
			return "", fmt.Errorf("error getting value for %s: %w", name, err)
		}
		if encodeBase64 {
			value = base64.StdEncoding.EncodeToString([]byte(value))
		}
		plainValues[name] = value
		if withMetadata {
			fi := exportItem{Value: value, IsPlaintext: item.IsPlaintext()}
			if item.EncryptedAt() != nil {
				fi.EncryptedAt = item.EncryptedAt().Format(time.RFC3339)
			}
			if h := item.Hash(); h != "" {
				fi.Hash = h
			}
			dataMap[name] = fi
		} else {
			dataMap[name] = value
		}
	}
	switch format {
	case "json":
		data, err := json.MarshalIndent(dataMap, "", "  ")
		return string(data), err
	case "yaml", "yml":
		data, err := yaml.Marshal(dataMap)
		return string(data), err
	case "env", "envars", "envar", ".env":
		var b strings.Builder
		for _, name := range names {
			value := strings.ReplaceAll(plainValues[name], "\\", "\\\\")
			value = strings.ReplaceAll(value, "\"", "\\\"")
			b.WriteString(fmt.Sprintf("%s=\"%s\"\n", name, value))
		}
		return b.String(), nil
	default:
		return "", fmt.Errorf("unsupported export format %q (use json, yaml or env)", format)
	}
}

func (vvp *VaultViewPage) showExportForm() {
	form := tview.NewForm()
	form.AddInputField("Format", "json", 20, nil, nil)
	form.AddCheckbox("Base64 encode values", false, nil)
	form.AddCheckbox("Include metadata", false, nil)
	vvp.GetTUI().ShowModalForm("Export Vault", form, "Export", "Cancel", func() {
		format := strings.ToLower(strings.TrimSpace(form.GetFormItem(0).(*tview.InputField).GetText()))
		if format == "" {
			format = "json"
		}
		encode := form.GetFormItem(1).(*tview.Checkbox).IsChecked()
		meta := form.GetFormItem(2).(*tview.Checkbox).IsChecked()
		result, err := vvp.buildExport(format, encode, meta, "")
		if err != nil {
			vvp.ShowError(err.Error())
			return
		}
		vvp.GetTUI().ShowTextModal("Export ("+format+")", result, vvp.restoreFocusFn())
	}, nil, vvp.restoreFocusFn())
}

func (vvp *VaultViewPage) selectedItemName() string {
	row, _ := vvp.itemsTable.GetSelection()
	if row < 1 || row >= vvp.itemsTable.GetRowCount() {
		return ""
	}
	nameCell := vvp.itemsTable.GetCell(row, 0)
	if nameCell == nil {
		return ""
	}
	name := nameCell.Text
	if name == "" || name == "No items found" {
		return ""
	}
	return name
}

func (vvp *VaultViewPage) showExportItemForm() {
	name := vvp.selectedItemName()
	if name == "" {
		vvp.ShowError("Select a secret in the Items table first")
		return
	}
	form := tview.NewForm()
	form.AddInputField("Format", "json", 20, nil, nil)
	form.AddCheckbox("Base64 encode value", false, nil)
	form.AddCheckbox("Include metadata", false, nil)
	vvp.GetTUI().ShowModalForm("Export Secret: "+name, form, "Export", "Cancel", func() {
		format := strings.ToLower(strings.TrimSpace(form.GetFormItem(0).(*tview.InputField).GetText()))
		if format == "" {
			format = "json"
		}
		encode := form.GetFormItem(1).(*tview.Checkbox).IsChecked()
		meta := form.GetFormItem(2).(*tview.Checkbox).IsChecked()
		result, err := vvp.buildExport(format, encode, meta, name)
		if err != nil {
			vvp.ShowError(err.Error())
			return
		}
		vvp.GetTUI().ShowTextModal("Export "+name+" ("+format+")", result, vvp.restoreFocusFn())
	}, nil, vvp.restoreFocusFn())
}

func (vvp *VaultViewPage) showGrantK8sForm() {
	form := tview.NewForm()
	form.AddCheckbox("Prefer quantum-safe key", true, nil)
	vvp.GetTUI().ShowModalForm("Grant Access via Kubernetes", form, "Grant", "Cancel", func() {
		preferPQ := form.GetFormItem(0).(*tview.Checkbox).IsChecked()
		if vvp.vault == nil {
			return
		}
		if vvp.vault.IsLocked() {
			vvp.ShowError("Cannot grant access while the vault is locked. Press l to unlock it first.")
			return
		}
		pkStr, err := session.GetPublicKeyFromK8sPreferred(config.AppNameLowerCase, preferPQ)
		if err != nil {
			vvp.ShowError(fmt.Sprintf("Error getting Kubernetes public key: %v", err))
			return
		}
		pk, err := crypto.PublicKeyFromString(pkStr)
		if err != nil {
			vvp.ShowError(fmt.Sprintf("Invalid Kubernetes public key: %v", err))
			return
		}
		if _, err := vvp.vault.Share(pk); err != nil {
			vvp.ShowError(fmt.Sprintf("Error granting vault access: %v", err))
			return
		}
		vvp.Notify("Granted vault access to Kubernetes environment")
		vvp.reloadVault()
	}, nil, vvp.restoreFocusFn())
}

func (vvp *VaultViewPage) showUpdateMetadataForm() {
	form := tview.NewForm()
	form.AddInputField("Vault Name", vvp.vault.Name, 50, nil, nil)
	form.AddInputField("K8s Namespace", vvp.vault.Namespace, 50, nil, nil)
	form.AddInputField("K8s Secret Type", vvp.vault.Type, 50, nil, nil)
	for i := 0; i < form.GetFormItemCount(); i++ {
		if field, ok := form.GetFormItem(i).(*tview.InputField); ok {
			utils.AttachPasteHandler(field)
		}
	}
	vvp.GetTUI().ShowModalForm("Update Vault Metadata", form, "Save", "Cancel", func() {
		name := strings.TrimSpace(form.GetFormItem(0).(*tview.InputField).GetText())
		namespace := strings.TrimSpace(form.GetFormItem(1).(*tview.InputField).GetText())
		secretType := strings.TrimSpace(form.GetFormItem(2).(*tview.InputField).GetText())
		if err := vvp.vault.Update(name, namespace, secretType, nil); err != nil {
			vvp.ShowError(fmt.Sprintf("Error updating vault metadata: %v", err))
			return
		}
		vvp.Notify("Updated vault metadata")
		vvp.reloadVault()
	}, nil, vvp.restoreFocusFn())
}

func (vvp *VaultViewPage) showK8sSecretForm() {
	form := tview.NewForm()
	form.AddInputField("Secret File *", "", 60, nil, nil)
	if field, ok := form.GetFormItem(0).(*tview.InputField); ok {
		utils.AttachPasteHandler(field)
	}
	vvp.GetTUI().ShowModalForm("From K8s Secret", form, "Transform", "Cancel", func() {
		path := utils.ExpandPath(form.GetFormItem(0).(*tview.InputField).GetText())
		if path == "" {
			vvp.ShowError("Secret file path is required")
			return
		}
		data, err := os.ReadFile(path)
		if err != nil {
			vvp.ShowError(fmt.Sprintf("Error reading file: %v", err))
			return
		}
		if err := vvp.vault.Update("", "", "", data); err != nil {
			vvp.ShowError(fmt.Sprintf("Error transforming K8s Secret: %v", err))
			return
		}
		vvp.Notify("Transformed K8s Secret into vault")
		vvp.reloadVault()
	}, nil, vvp.restoreFocusFn())
}

func detectRefType(path string) (string, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	var data any
	if err := json.Unmarshal(content, &data); err == nil {
		if _, isString := data.(string); isString {
			return "", nil
		}
		return "json", nil
	}
	if err := yaml.Unmarshal(content, &data); err == nil {
		if _, isString := data.(string); isString {
			return "", nil
		}
		return "yaml", nil
	}
	return "", nil
}

func (vvp *VaultViewPage) showRefForm() {
	form := tview.NewForm()
	form.AddInputField("File *", "", 60, nil, nil)
	form.AddInputField("Secret Prefix", "", 40, nil, nil)
	form.AddCheckbox("Overwrite existing secrets", false, nil)
	form.AddCheckbox("Preview only (dry run)", false, nil)
	for i := 0; i < form.GetFormItemCount(); i++ {
		if field, ok := form.GetFormItem(i).(*tview.InputField); ok {
			utils.AttachPasteHandler(field)
		}
	}
	vvp.GetTUI().ShowModalForm("Reference File into Vault", form, "Reference", "Cancel", func() {
		path := utils.ExpandPath(form.GetFormItem(0).(*tview.InputField).GetText())
		if path == "" {
			vvp.ShowError("File path is required")
			return
		}
		prefix := strings.TrimSpace(form.GetFormItem(1).(*tview.InputField).GetText())
		force := form.GetFormItem(2).(*tview.Checkbox).IsChecked()
		preview := form.GetFormItem(3).(*tview.Checkbox).IsChecked()
		refType, err := detectRefType(path)
		if err != nil {
			vvp.ShowError(fmt.Sprintf("Error reading file: %v", err))
			return
		}
		if prefix == "" && refType == "" {
			vvp.ShowError("Secret prefix is required for non-YAML/JSON files")
			return
		}
		result, conflicting, err := vvp.vault.Ref(refType, path, prefix, force, true, preview)
		if conflicting {
			vvp.ShowError("Conflict found. Use a different prefix or enable overwrite.")
			return
		}
		if err != nil {
			vvp.ShowError(fmt.Sprintf("Error referencing file: %v", err))
			return
		}
		if preview {
			vvp.GetTUI().ShowTextModal("Reference Preview", result, vvp.restoreFocusFn())
			return
		}
		vvp.Notify("Referenced file with vault")
		vvp.reloadVault()
	}, nil, vvp.restoreFocusFn())
}

func (vvp *VaultViewPage) showDerefForm() {
	form := tview.NewForm()
	form.AddInputField("File *", "", 60, nil, nil)
	form.AddCheckbox("Preview only (do not write file)", false, nil)
	if field, ok := form.GetFormItem(0).(*tview.InputField); ok {
		utils.AttachPasteHandler(field)
	}
	vvp.GetTUI().ShowModalForm("Dereference File", form, "Dereference", "Cancel", func() {
		path := utils.ExpandPath(form.GetFormItem(0).(*tview.InputField).GetText())
		if path == "" {
			vvp.ShowError("File path is required")
			return
		}
		if vvp.vault.IsLocked() {
			vvp.ShowError("Cannot dereference while the vault is locked. Press l to unlock it first.")
			return
		}
		preview := form.GetFormItem(1).(*tview.Checkbox).IsChecked()
		result, err := vvp.vault.DeRef(path, preview)
		if err != nil {
			vvp.ShowError(fmt.Sprintf("Error dereferencing file: %v", err))
			return
		}
		if preview {
			vvp.GetTUI().ShowTextModal("Dereference Preview", result, vvp.restoreFocusFn())
			return
		}
		vvp.Notify(fmt.Sprintf("Dereferenced %s", path))
	}, nil, vvp.restoreFocusFn())
}

func (vvp *VaultViewPage) showRunForm() {
	form := tview.NewForm()
	form.AddInputField("Command", "", 60, nil, nil)
	form.AddInputField("Env Prefix", "", 30, nil, nil)
	if field, ok := form.GetFormItem(0).(*tview.InputField); ok {
		field.SetPlaceholder("Leave empty for an interactive shell")
		utils.AttachPasteHandler(field)
	}
	if field, ok := form.GetFormItem(1).(*tview.InputField); ok {
		utils.AttachPasteHandler(field)
	}
	vvp.GetTUI().ShowModalForm("Run with Vault Secrets", form, "Run", "Cancel", func() {
		command := strings.TrimSpace(form.GetFormItem(0).(*tview.InputField).GetText())
		prefix := strings.TrimSpace(form.GetFormItem(1).(*tview.InputField).GetText())
		vvp.runVaultCommand(prefix, command)
	}, nil, vvp.restoreFocusFn())
}

func (vvp *VaultViewPage) runVaultCommand(prefix, command string) {
	if vvp.vault == nil {
		return
	}
	if vvp.vault.IsLocked() {
		vvp.ShowError("Cannot run with secrets while the vault is locked. Press l to unlock it first.")
		return
	}
	secrets, err := vvp.vault.GetAllValues()
	if err != nil {
		vvp.ShowError(fmt.Sprintf("Error loading secrets: %v", err))
		return
	}
	var argv []string
	if command == "" {
		shell := os.Getenv("SHELL")
		if shell == "" {
			if runtime.GOOS == "windows" {
				if _, err := exec.LookPath("powershell"); err == nil {
					shell = "powershell"
				} else if shell = os.Getenv("COMSPEC"); shell == "" {
					shell = "cmd.exe"
				}
			} else {
				shell = "/bin/sh"
			}
		}
		argv = []string{shell}
	} else {
		argv = strings.Fields(command)
		if len(argv) == 0 {
			vvp.ShowError("Command is empty")
			return
		}
	}
	cmd := exec.Command(argv[0], argv[1:]...)
	env := make([]string, 0, len(os.Environ())+len(secrets))
	for _, envar := range os.Environ() {
		if !strings.HasPrefix(envar, "SLV_ENV_SECRET_") {
			env = append(env, envar)
		}
	}
	for name, value := range secrets {
		if prefix != "" {
			name = prefix + name
		}
		env = append(env, name+"="+string(value))
	}
	cmd.Env = env
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	app := vvp.GetTUI().GetApplication()
	var runErr error
	suspended := app.Suspend(func() {
		runErr = cmd.Run()
	})
	go func() {
		app.QueueUpdateDraw(func() {
			if !suspended {
				vvp.ShowError("Could not suspend the terminal to run the command")
				return
			}
			if runErr != nil {
				vvp.ShowError(fmt.Sprintf("Command failed: %v", runErr))
			} else {
				vvp.Notify("Command completed")
			}
			vvp.reloadVault()
		})
	}()
}
