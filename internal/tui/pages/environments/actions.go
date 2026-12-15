package environments

import (
	"fmt"
	"strings"

	"github.com/rivo/tview"
	"slv.sh/slv/internal/core/config"
	"slv.sh/slv/internal/core/environments"
	"slv.sh/slv/internal/core/profiles"
	"slv.sh/slv/internal/core/session"
	"slv.sh/slv/internal/tui/clipboard"
	"slv.sh/slv/internal/tui/interfaces"
	"slv.sh/slv/internal/tui/utils"
)

func (ep *EnvironmentsPage) selectedEnvFromList() *environments.Environment {
	selected := ep.browseEnvsList.GetCurrentItem()
	if selected < 0 || selected >= ep.browseEnvsList.GetItemCount() {
		return nil
	}
	mainText, _ := ep.browseEnvsList.GetItemText(selected)
	if !strings.HasPrefix(mainText, "🔍 ") {
		return nil
	}
	name := strings.TrimPrefix(mainText, "🔍 ")
	return ep.searchEnvMap[name]
}

func (ep *EnvironmentsPage) focusSearch() {
	if ep.browseEnvsDetails != nil || ep.browseEnvsEDSTable != nil {
		ep.showSearchView()
		if ep.navigation != nil {
			ep.navigation.updateFocusGroupForSearch()
		}
	}
	if ep.navigation != nil {
		for i, component := range ep.navigation.focusGroup {
			if component == ep.browseEnvsSearch {
				ep.navigation.currentFocus = i
				break
			}
		}
		ep.navigation.highlightFocus()
		ep.navigation.updateHelpText()
	}
	ep.GetTUI().GetApplication().SetFocus(ep.browseEnvsSearch)
	ep.UpdateStatus("Search Environments: Type to search (name, email, tag, public key or EDS)")
}

func (ep *EnvironmentsPage) ResetAndReload() {
	ep.GetTUI().GetNavigation().ShowEnvironments(true)
}

func (ep *EnvironmentsPage) currentSelectedEnv() *environments.Environment {
	if ep.browseEnvsDetails != nil && ep.currentDetailsEnv != nil {
		for _, component := range ep.navigation.focusGroup {
			if component == ep.browseEnvsDetails {
				return ep.currentDetailsEnv
			}
		}
	}
	return ep.selectedEnvFromList()
}

func (ep *EnvironmentsPage) deleteSelectedEnv() {
	env := ep.currentSelectedEnv()
	if env == nil {
		ep.ShowError("No environment selected")
		return
	}
	ep.deleteEnvFromProfile(env)
}

func (ep *EnvironmentsPage) editSelectedEnv() {
	env := ep.currentSelectedEnv()
	if env == nil {
		ep.ShowError("No environment selected")
		return
	}
	ep.editEnvFieldsModal(env)
}

func (ep *EnvironmentsPage) editEnvFieldsModal(env *environments.Environment) {
	profile, err := profiles.GetActiveProfile()
	if err != nil {
		ep.ShowError(fmt.Sprintf("No active profile: %v", err))
		return
	}
	form := tview.NewForm()
	form.AddInputField("Name", env.Name, 50, nil, nil)
	form.AddInputField("Email", env.Email, 50, nil, nil)
	form.AddInputField("Tags", strings.Join(env.Tags, ", "), 50, nil, nil)
	for i := 0; i < form.GetFormItemCount(); i++ {
		if field, ok := form.GetFormItem(i).(*tview.InputField); ok {
			utils.AttachPasteHandler(field)
		}
	}
	ep.GetTUI().ShowModalForm("Edit Environment: "+envLabel(env), form, "Save", "Cancel", func() {
		updated := *env
		updated.Name = strings.TrimSpace(form.GetFormItem(0).(*tview.InputField).GetText())
		updated.Email = strings.TrimSpace(form.GetFormItem(1).(*tview.InputField).GetText())
		tags := strings.Split(form.GetFormItem(2).(*tview.InputField).GetText(), ",")
		updated.Tags = nil
		for _, tag := range tags {
			if tag = strings.TrimSpace(tag); tag != "" {
				updated.Tags = append(updated.Tags, tag)
			}
		}
		if err := profile.PutEnv(&updated); err != nil {
			ep.ShowError(fmt.Sprintf("Error updating environment: %v", err))
			return
		}
		ep.Notify(fmt.Sprintf("Updated environment: %s", envLabel(&updated)))
		ep.refreshAfterChange()
	}, nil, func() {
		ep.GetTUI().GetApplication().SetFocus(ep.browseEnvsList)
	})
}

func (ep *EnvironmentsPage) openActionsForList() {
	env := ep.selectedEnvFromList()
	if env == nil {
		ep.ShowInfo("Select an environment from the list to open actions")
		return
	}
	ep.openEnvActions(env, ep.browseEnvsList)
}

func (ep *EnvironmentsPage) openActionsForDetails() {
	if ep.currentDetailsEnv == nil {
		return
	}
	ep.openEnvActions(ep.currentDetailsEnv, ep.browseEnvsDetails)
}

func (ep *EnvironmentsPage) openEnvActions(env *environments.Environment, restore tview.Primitive) {
	restoreFocus := func() {
		if restore != nil {
			ep.GetTUI().GetApplication().SetFocus(restore)
		}
	}
	envName := env.Name
	if envName == "" {
		envName = "Unnamed"
	}
	items := []interfaces.ActionMenuItem{
		{
			Label:       "Copy EDS",
			Description: "Copy environment definition string to clipboard",
			Action: func() {
				eds, err := env.ToDefStr(false)
				if err != nil {
					ep.ShowError(err.Error())
					return
				}
				clipboard.Write(clipboard.FmtText, []byte(eds))
				ep.Notify(fmt.Sprintf("Copied EDS for %s", envName))
			},
		},
		{
			Label:       "Edit environment fields",
			Description: "Edit name, email and tags",
			Action:      func() { ep.editEnvFieldsModal(env) },
		},
		{
			Label:       "Set as root environment",
			Description: "Set this environment as the active profile root",
			Action:      func() { ep.setEnvAsRoot(env) },
		},
		{
			Label:       "Register as self environment",
			Description: "Use this user environment as self on this machine",
			Action:      func() { ep.registerEnvAsSelf(env) },
		},
		{
			Label:       "Show root environment",
			Description: "View the active profile root environment",
			Action:      ep.showRootEnvironment,
		},
		{
			Label:       "Show self environment",
			Description: "View the environment registered on this machine",
			Action:      ep.showSelfEnvironment,
		},
		{
			Label:       "Show Kubernetes environment",
			Description: "View cluster info and registered K8s environment key",
			Action:      ep.showK8sEnvironmentForm,
		},
		{
			Label:       "Delete from active profile",
			Description: "Remove this environment from the active profile",
			Action:      func() { ep.deleteEnvFromProfile(env) },
			Danger:      true,
		},
	}
	ep.GetTUI().ShowActionMenu("Environment Actions: "+envName, items, restoreFocus)
}

func (ep *EnvironmentsPage) openActionsForEDS() {
	env := ep.currentEDSEnv
	if env == nil {
		return
	}
	envName := env.Name
	if envName == "" {
		envName = "Unnamed"
	}
	items := []interfaces.ActionMenuItem{
		{
			Label:       "Add to active profile",
			Description: "Import this environment into the active profile",
			Action:      func() { ep.addEDSToProfile(env, false) },
		},
		{
			Label:       "Set as root in active profile",
			Description: "Add to profile and set as root environment",
			Action:      func() { ep.addEDSToProfile(env, true) },
		},
		{
			Label:       "Copy EDS",
			Description: "Copy environment definition string to clipboard",
			Action: func() {
				if eds, err := env.ToDefStr(false); err == nil {
					clipboard.Write(clipboard.FmtText, []byte(eds))
					ep.Notify("Copied EDS")
				}
			},
		},
	}
	ep.GetTUI().ShowActionMenu("EDS Environment Actions: "+envName, items, func() {
		if ep.browseEnvsEDSTable != nil {
			ep.GetTUI().GetApplication().SetFocus(ep.browseEnvsEDSTable)
		}
	})
}

func (ep *EnvironmentsPage) refreshAfterChange() {
	ep.GetTUI().GetComponents().RefreshInfoBar()
	ep.GetTUI().GetNavigation().ShowEnvironments(true)
}

func (ep *EnvironmentsPage) deleteEnvFromProfile(env *environments.Environment) {
	profile, err := profiles.GetActiveProfile()
	if err != nil {
		ep.ShowError(fmt.Sprintf("No active profile: %v", err))
		return
	}
	if !profile.IsPushSupported() {
		ep.ShowError(fmt.Sprintf("Profile (%s) does not support deleting environments", profile.Name()))
		return
	}
	ep.GetTUI().ShowConfirmationWithFocus(
		fmt.Sprintf("Are you sure you want to delete environment '%s' from profile '%s'?", envLabel(env), profile.Name()),
		"Delete", "Cancel",
		func() {
			if err := profile.DeleteEnv(env.PublicKey); err != nil {
				ep.ShowError(fmt.Sprintf("Error deleting environment: %v", err))
				return
			}
			ep.Notify(fmt.Sprintf("Deleted environment: %s", envLabel(env)))
			ep.refreshAfterChange()
		}, nil, func() {
			ep.GetTUI().GetApplication().SetFocus(ep.browseEnvsList)
		})
}

func (ep *EnvironmentsPage) setEnvAsRoot(env *environments.Environment) {
	profile, err := profiles.GetActiveProfile()
	if err != nil {
		ep.ShowError(fmt.Sprintf("No active profile: %v", err))
		return
	}
	if err := profile.SetRoot(env); err != nil {
		ep.ShowError(fmt.Sprintf("Error setting root environment: %v", err))
		return
	}
	ep.Notify(fmt.Sprintf("Set %s as root environment", envLabel(env)))
	ep.refreshAfterChange()
}

func (ep *EnvironmentsPage) registerEnvAsSelf(env *environments.Environment) {
	if env.EnvType != environments.USER {
		ep.ShowError("Only user environments can be registered as self")
		return
	}
	if env.SecretBinding == "" {
		form := tview.NewForm()
		form.AddPasswordField("Secret Binding *", "", 60, '*', nil)
		if field, ok := form.GetFormItem(0).(*tview.InputField); ok {
			utils.AttachPasteHandler(field)
		}
		ep.GetTUI().ShowModalForm("Secret Binding Required", form, "Register", "Cancel", func() {
			binding := strings.TrimSpace(form.GetFormItem(0).(*tview.InputField).GetText())
			if binding == "" {
				ep.ShowError("Secret binding is required")
				return
			}
			copied := *env
			copied.SecretBinding = binding
			ep.finishRegisterSelf(&copied)
		}, nil, func() {
			ep.GetTUI().GetApplication().SetFocus(ep.browseEnvsList)
		})
		return
	}
	copied := *env
	ep.finishRegisterSelf(&copied)
}

func (ep *EnvironmentsPage) finishRegisterSelf(env *environments.Environment) {
	if err := env.SetAsSelf(); err != nil {
		ep.ShowError(fmt.Sprintf("Error registering self environment: %v", err))
		return
	}
	ep.Notify(fmt.Sprintf("Registered self environment: %s", envLabel(env)))
	ep.refreshAfterChange()
	eds, _ := env.ToDefStr(true)
	ep.ShowInfo("Registered as self environment.\n\n" + formatEnvDetails(env) + "\n\nEDS:\n" + eds)
}

func (ep *EnvironmentsPage) addEDSToProfile(env *environments.Environment, asRoot bool) {
	profile, err := profiles.GetActiveProfile()
	if err != nil {
		ep.ShowError(fmt.Sprintf("No active profile: %v", err))
		return
	}
	if !profile.IsPushSupported() {
		ep.ShowError(fmt.Sprintf("Profile (%s) does not support adding environments", profile.Name()))
		return
	}
	if asRoot {
		err = profile.SetRoot(env)
	} else {
		err = profile.PutEnv(env)
	}
	if err != nil {
		ep.ShowError(fmt.Sprintf("Error adding environment: %v", err))
		return
	}
	if asRoot {
		ep.Notify(fmt.Sprintf("Set %s as root environment", envLabel(env)))
	} else {
		ep.Notify(fmt.Sprintf("Added environment: %s", envLabel(env)))
	}
	ep.refreshAfterChange()
}

func envLabel(env *environments.Environment) string {
	if env == nil {
		return "-"
	}
	if env.Name != "" {
		return env.Name
	}
	return "Unnamed"
}

func formatEnvDetails(env *environments.Environment) string {
	if env == nil {
		return "No environment"
	}
	eds, err := env.ToDefStr(false)
	var b strings.Builder
	b.WriteString("Name: " + envLabel(env) + "\n")
	b.WriteString("Type: " + string(env.EnvType) + "\n")
	if env.Email != "" {
		b.WriteString("Email: " + env.Email + "\n")
	}
	if len(env.Tags) > 0 {
		b.WriteString("Tags: " + strings.Join(env.Tags, ", ") + "\n")
	}
	b.WriteString("Public Key: " + env.PublicKey + "\n")
	if env.SecretBinding != "" {
		b.WriteString("Secret Binding: " + env.SecretBinding + "\n")
	}
	if err == nil {
		b.WriteString("EDS: " + eds)
	} else {
		b.WriteString("EDS: error: " + err.Error())
	}
	return b.String()
}

func (ep *EnvironmentsPage) showRootEnvironment() {
	profile, err := profiles.GetActiveProfile()
	if err != nil {
		ep.ShowError(fmt.Sprintf("No active profile: %v", err))
		return
	}
	root, err := profile.GetRoot()
	if err != nil {
		ep.ShowError(fmt.Sprintf("Error getting root environment: %v", err))
		return
	}
	if root == nil {
		ep.ShowInfo("No environment registered as root.")
		return
	}
	ep.GetTUI().ShowTextModal("Root Environment: "+envLabel(root), formatEnvDetails(root), ep.navigation.restoreFocusForCurrent())
}

func (ep *EnvironmentsPage) showSelfEnvironment() {
	self := environments.GetSelf()
	if self == nil {
		ep.ShowInfo("No environment registered as self.")
		return
	}
	ep.GetTUI().ShowTextModal("Self Environment: "+envLabel(self), formatEnvDetails(self), ep.navigation.restoreFocusForCurrent())
}

func (ep *EnvironmentsPage) showK8sEnvironmentForm() {
	form := tview.NewForm()
	form.AddCheckbox("Prefer quantum-safe key", true, nil)
	ep.GetTUI().ShowModalForm("Show Kubernetes Environment", form, "View", "Cancel", func() {
		preferPQ := form.GetFormItem(0).(*tview.Checkbox).IsChecked()
		ep.showK8sEnvironment(preferPQ)
	}, nil, ep.navigation.restoreFocusForCurrent())
}

func (ep *EnvironmentsPage) showK8sEnvironment(preferPQ bool) {
	name, address, user, err := session.GetK8sClusterInfo()
	if err != nil {
		ep.ShowError(fmt.Sprintf("Error getting Kubernetes cluster info: %v", err))
		return
	}
	pk, err := session.GetPublicKeyFromK8sPreferred(config.AppNameLowerCase, preferPQ)
	if err != nil {
		ep.ShowError(fmt.Sprintf("Error getting Kubernetes environment key: %v", err))
		return
	}
	var env *environments.Environment
	if profile, err := profiles.GetActiveProfile(); err == nil && profile != nil {
		env, _ = profile.GetEnv(pk)
	}
	var b strings.Builder
	if env != nil {
		b.WriteString(formatEnvDetails(env))
	} else {
		b.WriteString("Public Key: " + pk)
	}
	b.WriteString(fmt.Sprintf("\n\nK8s Cluster Info:\nName: %s\nAddress: %s\nUser: %s", name, address, user))
	ep.GetTUI().ShowTextModal("Kubernetes Environment", b.String(), ep.navigation.restoreFocusForCurrent())
}

func (fn *FormNavigation) restoreFocusForCurrent() func() {
	return func() {
		if fn.currentFocus >= 0 && fn.currentFocus < len(fn.focusGroup) {
			fn.ep.GetTUI().GetApplication().SetFocus(fn.focusGroup[fn.currentFocus])
		} else {
			fn.ep.GetTUI().GetApplication().SetFocus(fn.ep.browseEnvsList)
		}
	}
}
