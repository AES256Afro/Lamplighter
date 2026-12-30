package agent

import "regexp"

// Task passwords are sealed in task_credentials, but the activity log stored
// them again in plain text: the input of save_task_credential and the output
// of list_task_credentials are recorded like any other tool call. The same
// goes for an API key the bbot skill passes on the command line. The helpers
// below blank those values in what the activity row keeps. The model's own
// context is unchanged: it needs the password to sign in.

const lamplighterRedacted = "[redacted]"

var (
	// A non-empty JSON string value of a "password" key. An empty value stays:
	// in list_task_credentials it means "register this account".
	lamplighterPasswordJSON = regexp.MustCompile(`("password"\s*:\s*)"(?:[^"\\]|\\.)+"`)
	// bbot's per-module key, as skills/bbot-recon passes it.
	lamplighterBbotKey = regexp.MustCompile(`(modules\.[\w.-]+\.api_key=)[^\s"'\\]+`)
)

// lamplighterCredentialTool reports whether a tool's input or output carries
// task passwords.
func lamplighterCredentialTool(tool string) bool {
	return tool == "save_task_credential" || tool == "list_task_credentials"
}

// lamplighterRedactToolText returns text as the activity log should keep it
// for the given tool.
func lamplighterRedactToolText(tool, text string) string {
	if lamplighterCredentialTool(tool) {
		text = lamplighterPasswordJSON.ReplaceAllString(text, `${1}"`+lamplighterRedacted+`"`)
	}
	return lamplighterBbotKey.ReplaceAllString(text, `${1}`+lamplighterRedacted)
}
