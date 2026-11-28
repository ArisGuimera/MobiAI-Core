package brain

import (
	"os"
	"path/filepath"
	"strings"
)

// cardLineEnding returns the line ending git checks this project's text
// files out with: "\r\n" under core.autocrlf=true (the Git for Windows
// default), "\n" otherwise. Cards written with LF in a CRLF checkout made
// `git add` warn about every one of them. Only a project with its own .git
// counts: outside a work tree git config still answers from the global
// settings. The commit is LF either way: git converts on add.
func cardLineEnding(root string) string {
	if _, err := os.Stat(filepath.Join(root, ".git")); err != nil {
		return "\n"
	}
	out, err := runGit(root, "", "config", "--get", "core.autocrlf")
	if err == nil && strings.EqualFold(strings.TrimSpace(out), "true") {
		return "\r\n"
	}
	return "\n"
}

// withLineEnding returns text with every line ending turned into eol.
func withLineEnding(text, eol string) string {
	text = normalizeNewlines(text)
	if eol == "\n" {
		return text
	}
	return strings.ReplaceAll(text, "\n", eol)
}
