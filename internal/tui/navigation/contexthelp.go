package navigation

import "fmt"

func (n *Navigation) ShowContextHelp() {
	page := n.app.GetRouter().GetCurrentPage()
	var title, body string
	switch page {
	case "main":
		title = "Main Menu Help"
		body = `Main Menu

↑/↓ or j/k     Move selection
Enter          Open selected item
v p e s h      Vaults / Profiles / Environments / System / Help
1–5            Jump to Vaults / Profiles / Environments / System / Help
? or F1        Context help / full help page
Esc or q       Quit

Recent vaults appear below the menu when available.`
	case "vaults":
		title = "Vault Browser Help"
		body = `Vault Browser

↑/↓ or j/k     Navigate
Enter or →     Open directory or vault
← or Backspace Parent directory
Tab            Switch directories / vault files
a              New vault
e              Edit selected vault
d              Delete selected vault
r              Refresh / rescan directory
/              Filter vault files
m              Actions (rename, recursive search, details summary)
1–5            Jump to another section
Esc or q       Back`
	case "vault-details":
		title = "Vault View Help"
		body = `Vault View

Tab             Switch Metadata / Access / Items tables
↑/↓            Navigate rows
Enter          View secret or accessor details
c              Copy selected secret value
a              Add secret (Items table)
e              Edit secret (Items table) / Edit vault (Metadata or Access)
d              Delete selected secret (Items table)
l              Lock / unlock vault
r              Reload vault
/              Filter secrets (Items table)
m              Actions
1–5            Jump to another section
Esc or q       Back to vault browser`
	case "vault-edit":
		title = "Vault Edit Help"
		body = `Edit Vault

Tab / Shift+Tab  Next / previous section
↑/↓              Move between fields in a section
Space            Toggle checkbox
Enter            Activate button / add search result
d                Remove selected environment from access list
Ctrl+S           Save changes
Esc              Cancel / back`
	case "new-vault":
		title = "New Vault Help"
		body = `New Vault

Tab / Shift+Tab  Next / previous section
↑/↓              Move between fields in a section
Space            Toggle checkbox
Enter            Search/add environment or activate button
d                Remove selected environment from access list
Ctrl+S           Create vault
Esc              Cancel / back`
	case "environments":
		title = "Environments Help"
		body = `Environments

↑/↓            Navigate results / fields
Enter          View environment details (and Enter again to edit a field)
a              New environment wizard
e              Edit selected environment (Name / Email / Tags)
d              Delete selected environment from active profile
c              Copy selected field / public key
/              Focus search (name, email, tag, public key or EDS)
r              Refresh list
m              Actions (copy EDS, delete, root, self, K8s)
Tab            Switch panels / search
Backspace/Esc  Back from details or EDS view
Esc or q       Back to main menu`
	case "environments_new":
		title = "New Environment Help"
		body = `New Environment Wizard

↑/↓            Select provider / navigate
Enter          Select / next / create
Tab            Next field or button
Space          Toggle checkbox
Ctrl+S         Submit current step
Esc            Previous step / cancel`
	case "profiles":
		title = "Profiles Help"
		body = `Profiles

↑/↓            Navigate
Enter          Activate selected profile
a              New profile (git / http remote)
s              Sync active profile
d              Delete selected profile
r              Refresh
c              Copy profile name
/              Filter profiles
m              Actions menu
1–5            Jump to another section
Esc or q       Back to main menu`
	case "system":
		title = "System Help"
		body = `System

↑/↓            Navigate actions
Enter          Run selected action
r              Refresh system information
c              Copy system info to clipboard
1–5            Jump to another section
Esc or q       Back to main menu`
	case "help":
		title = "Help"
		body = `Help

Esc or q       Back to main menu`
	default:
		title = "Help"
		body = fmt.Sprintf("Current view: %s\n\nF1: Full help\nEsc: Back", page)
	}
	body += "\n\nF1: Full help page    Esc: Close this help    q: Back"
	n.app.ShowTextModal(title, body, nil)
}
