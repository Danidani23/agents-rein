package layouts

import (
	"slices"
	"strings"

	"github.com/Danidani23/agents-rein/internal/app/2_services/declaration"
)

// LookAlike is a file no row names that carries a sign of agent settings,
// listed as "looks like agent settings, not recognised" and never moved
// (D78); Sign says which.
type LookAlike struct {
	Path string
	Sign string
}

// frontmatterKeys are frontmatter keys agents read from a rule: the trigger
// and globs of Antigravity and Devin Desktop, Cursor's alwaysApply, GitHub
// Copilot's applyTo.
var frontmatterKeys = []string{"trigger", "globs", "alwaysApply", "applyTo"}

// settingsFolders are the folder names agents keep their settings in.
var settingsFolders = []string{"rules", "workflows", "commands", "skills"}

// IsMarkdown says whether relative names a Markdown file, Cursor's .mdc
// rules included. Only Markdown is looked at for signs, so the YAML of
// .github/workflows is never taken for an agent's workflow.
func IsMarkdown(relative string) bool {
	return strings.HasSuffix(relative, ".md") || strings.HasSuffix(relative, ".mdc")
}

// SignOf says whether the Markdown file at relative, which no row names,
// looks like agent settings by its path or by its content.
func SignOf(relative string, content string) (lookAlike LookAlike, found bool) {
	if !IsMarkdown(relative) {
		return LookAlike{}, false
	}
	sign, found := pathSign(relative)
	if !found {
		sign, found = frontmatterSign(content)
	}
	if !found {
		return LookAlike{}, false
	}
	return LookAlike{Path: relative, Sign: sign}, true
}

// pathSign is the sign in a file's path: a folder named rules, workflows,
// commands or skills directly inside a folder whose name starts with a
// dot, such as .cursor/rules.
func pathSign(relative string) (sign string, found bool) {
	segments := strings.Split(relative, "/")
	for index := 1; index < len(segments)-1; index++ {
		if strings.HasPrefix(segments[index-1], ".") && slices.Contains(settingsFolders, segments[index]) {
			return "in " + strings.Join(segments[:index+1], "/"), true
		}
	}
	return "", false
}

// frontmatterSign is the sign in a file's content: a top-level key of its
// frontmatter that agents read. Each line is read on its own, since such
// frontmatter is often not valid YAML, as with an unquoted glob.
func frontmatterSign(content string) (sign string, found bool) {
	frontmatter, _, hasFrontmatter, err := declaration.SplitFrontmatter(content)
	if !hasFrontmatter || err != nil {
		return "", false
	}
	for _, line := range strings.Split(frontmatter, "\n") {
		key, _, isField := strings.Cut(line, ":")
		if isField && slices.Contains(frontmatterKeys, key) {
			return "frontmatter key " + key, true
		}
	}
	return "", false
}
