// Package layouts is the table of the settings layouts rein knows in a
// project folder, one row per agent family's files (D74, D78), and the
// simple signs that flag a file no row names. It names paths and reads
// only the content it is handed.
package layouts

import (
	"path"
	"sort"
	"strings"
)

// Kind is what a file is to the agent that reads it, which tells distill
// how to take it in (D75).
type Kind string

const (
	// AlwaysOn is instructions loaded into every session.
	AlwaysOn Kind = "always-on"
	// Rule is a rule file, loaded by the trigger in its frontmatter.
	Rule Kind = "rule"
	// Workflow is a procedure the developer runs by hand as /name.
	Workflow Kind = "workflow"
	// Skill is a file of a skill's folder.
	Skill Kind = "skill"
	// Personal is the developer's own file, kept out of version control.
	Personal Kind = "personal"
	// Settings is a file of an agent's own settings tree, which the
	// converter of its format reads whole, as Claude Code's is.
	Settings Kind = "settings"
)

// The formats of the rows rein reads and does not write for, each naming
// the converter distill runs on their files (P8.2).
const (
	// WindsurfFormat is the rules with a trigger in their frontmatter and
	// the workflows that Windsurf began and Antigravity and Devin Desktop
	// read alike.
	WindsurfFormat = "windsurf"
	// AgentsMarkdownFormat is AGENTS.md: plain Markdown, always on.
	AgentsMarkdownFormat = "agents-md"
)

// Pattern is one place of a row. Path is relative to the project folder,
// with forward slashes, and names that path and every file below it, or,
// with a "*", what path.Match names, within one folder. InEveryFolder
// names the file in the project folder and in every folder below it, as
// AGENTS.md is read in each folder down to the one worked in.
type Pattern struct {
	Path          string
	Kind          Kind
	InEveryFolder bool
}

// Row is one agent family's files in a project, and the format whose
// converter takes them in.
type Row struct {
	// Name is the family's slug, such as antigravity.
	Name     string
	Format   string
	Patterns []Pattern
}

// Setting is one file in a known layout: its path in the project folder,
// the row that names it, the row's format and the file's kind.
type Setting struct {
	Path   string
	Row    string
	Format string
	Kind   Kind
}

// Known are the rows of the agents rein reads in a project and does not
// write for, as their makers' documentation names the files
// (docs/harness-management.md, "Antigravity's and Devin Desktop's
// settings"). A layout rein learns is a row here (D78).
func Known() []Row {
	return []Row{antigravity(), devinDesktop(), agentsMarkdown()}
}

// antigravity is .agents/ and the legacy folders Antigravity still reads:
// the rules folder's own files only, its workflows, and its skills, which
// Devin Desktop and Codex read too.
func antigravity() Row {
	var patterns []Pattern
	for _, folder := range []string{".agents", ".agent", "_agents", "_agent"} {
		patterns = append(patterns,
			Pattern{Path: folder + "/rules/*.md", Kind: Rule},
			Pattern{Path: folder + "/workflows/*.md", Kind: Workflow},
			Pattern{Path: folder + "/skills", Kind: Skill},
		)
	}
	return Row{Name: "antigravity", Format: WindsurfFormat, Patterns: patterns}
}

// devinDesktop is Devin Desktop's .devin/ and Windsurf's .windsurf/, which
// Devin Desktop, formerly Windsurf, still reads, with Windsurf's legacy
// single files.
func devinDesktop() Row {
	return Row{Name: "devin-desktop", Format: WindsurfFormat, Patterns: []Pattern{
		{Path: ".devin/global_rules.md", Kind: AlwaysOn},
		{Path: ".devin/rules/*.md", Kind: Rule},
		{Path: ".devin/workflows/*.md", Kind: Workflow},
		{Path: ".devin/skills", Kind: Skill},
		{Path: ".windsurf/global_rules.md", Kind: AlwaysOn},
		{Path: ".windsurf/rules/*.md", Kind: Rule},
		{Path: ".windsurf/workflows/*.md", Kind: Workflow},
		{Path: ".windsurf/skills", Kind: Skill},
		{Path: ".windsurfrules", Kind: AlwaysOn},
	}}
}

// agentsMarkdown is AGENTS.md with Devin Desktop's AGENT.md and the
// personal AGENTS.local.md, in every folder.
func agentsMarkdown() Row {
	return Row{Name: "agents-md", Format: AgentsMarkdownFormat, Patterns: []Pattern{
		{Path: "AGENTS.md", Kind: AlwaysOn, InEveryFolder: true},
		{Path: "AGENT.md", Kind: AlwaysOn, InEveryFolder: true},
		{Path: "AGENTS.local.md", Kind: Personal, InEveryFolder: true},
	}}
}

// ForAgent is the row of an agent rein writes for, from the paths its
// adapter names: what it reads in a project, which the converter of its
// format reads whole, and the developer's own files.
func ForAgent(name string, format string, projectPaths []string, personalPaths []string) Row {
	row := Row{Name: name, Format: format}
	for _, projectPath := range projectPaths {
		row.Patterns = append(row.Patterns, Pattern{Path: projectPath, Kind: Settings})
	}
	for _, personalPath := range personalPaths {
		row.Patterns = append(row.Patterns, Pattern{Path: personalPath, Kind: Personal})
	}
	return row
}

// Match finds the first row with a pattern naming relative, a file's path
// in the project folder with forward slashes.
func Match(rows []Row, relative string) (setting Setting, found bool) {
	for _, row := range rows {
		for _, pattern := range row.Patterns {
			if pattern.names(relative) {
				return Setting{Path: relative, Row: row.Name, Format: row.Format, Kind: pattern.Kind}, true
			}
		}
	}
	return Setting{}, false
}

// names says whether the pattern names the file at relative.
func (pattern Pattern) names(relative string) bool {
	if pattern.InEveryFolder {
		return path.Base(relative) == pattern.Path
	}
	if relative == pattern.Path || strings.HasPrefix(relative, pattern.Path+"/") {
		return true
	}
	matched, _ := path.Match(pattern.Path, relative)
	return matched
}

// Roots are the paths to look under on disk for the rows' files: each
// pattern's path up to the folder its first "*" is in, and the files named
// in every folder at the project folder's top. Sorted, each once.
func Roots(rows []Row) []string {
	seen := map[string]bool{}
	var roots []string
	for _, row := range rows {
		for _, pattern := range row.Patterns {
			root := pattern.Path
			if cut := strings.Index(root, "*"); cut >= 0 {
				root = path.Dir(root[:cut+1])
			}
			if !seen[root] {
				seen[root] = true
				roots = append(roots, root)
			}
		}
	}
	sort.Strings(roots)
	return roots
}
