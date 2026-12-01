// Package actor tells automation from people, and coding agents from both, by the names GitHub shows: one test for the commits, the
// pull requests and the issues.
package actor

import "strings"

// Bot reports whether a name or login is automation's: a GitHub App (`renovate[bot]`, `app/dependabot`), a known bot, or one named
// like a bot (`Renovate Bot`, `snyk-bot`).
func Bot(s string) bool {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.TrimPrefix(s, "app/")
	switch s {
	case "renovate", "dependabot", "github-actions", "jenkins", "dependabot-preview", "renovate-bot", "snyk-bot":
		return true
	}
	return strings.HasSuffix(s, "[bot]") || strings.HasSuffix(s, " bot") || strings.HasSuffix(s, "-bot") || strings.HasSuffix(s, "_bot")
}

// Branch reports whether a branch is a dependency bot's update branch (Renovate, Dependabot, Snyk). Snyk opens its pull requests
// under the account of the person who connected it, so its branch, not its author, tells them apart.
func Branch(name string) bool {
	for _, p := range []string{"renovate/", "dependabot/", "snyk-fix-", "snyk-upgrade-"} {
		if strings.HasPrefix(name, p) {
			return true
		}
	}
	return false
}

// agents are the coding agents that work as themselves on GitHub, by login (or name without one), lower case, with the assistant they
// are. Their commits, pull requests and issues are people's work with AI, not automation, though their logins end in [bot] (P-40).
var agents = map[string]string{ //nolint:gochecknoglobals // a fixed table
	"claude":                       "Claude",
	"claude[bot]":                  "Claude",
	"copilot":                      "Copilot",
	"copilot-swe-agent[bot]":       "Copilot",
	"devin-ai-integration[bot]":    "Devin",
	"google-labs-jules[bot]":       "Jules",
	"chatgpt-codex-connector[bot]": "Codex",
	"cursor[bot]":                  "Cursor",
	"cursoragent":                  "Cursor",
	"cursor-agent":                 "Cursor",
	"openhands-agent":              "OpenHands",
}

// Agent is the assistant a built-in coding agent's login (or name) is, "" for none.
func Agent(login string) string { return agents[strings.ToLower(strings.TrimSpace(login))] }
