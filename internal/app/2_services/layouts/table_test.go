package layouts

import (
	"strings"
	"testing"
)

// claudeCode is Claude Code's row, from the paths its adapter names.
var claudeCode = ForAgent("claude-code", "claude-code", []string{"CLAUDE.md", ".claude", ".mcp.json"}, []string{"CLAUDE.local.md"})

func TestMatch(t *testing.T) {
	rows := append([]Row{claudeCode}, Known()...)
	for _, testCase := range []struct {
		relative string
		row      string
		kind     Kind
	}{
		{".agents/rules/style.md", "antigravity", Rule},
		{".agents/workflows/release.md", "antigravity", Workflow},
		{".agents/skills/commit/SKILL.md", "antigravity", Skill},
		{".agents/skills/commit/scripts/run.sh", "antigravity", Skill},
		{".agent/rules/style.md", "antigravity", Rule},
		{"_agents/workflows/release.md", "antigravity", Workflow},
		{"_agent/skills/commit/SKILL.md", "antigravity", Skill},
		{".devin/global_rules.md", "devin-desktop", AlwaysOn},
		{".devin/rules/style.md", "devin-desktop", Rule},
		{".devin/workflows/release.md", "devin-desktop", Workflow},
		{".devin/skills/commit/SKILL.md", "devin-desktop", Skill},
		{".windsurf/global_rules.md", "devin-desktop", AlwaysOn},
		{".windsurf/rules/style.md", "devin-desktop", Rule},
		{".windsurf/workflows/release.md", "devin-desktop", Workflow},
		{".windsurf/skills/commit/SKILL.md", "devin-desktop", Skill},
		{".windsurfrules", "devin-desktop", AlwaysOn},
		{"AGENTS.md", "agents-md", AlwaysOn},
		{"services/api/AGENTS.md", "agents-md", AlwaysOn},
		{"AGENT.md", "agents-md", AlwaysOn},
		{"services/api/AGENTS.local.md", "agents-md", Personal},
		{"CLAUDE.md", "claude-code", Settings},
		{".claude/rules/go.md", "claude-code", Settings},
		{".mcp.json", "claude-code", Settings},
		{"CLAUDE.local.md", "claude-code", Personal},
		// the first row wins: a file of a skill's folder stays the skill's
		{".agents/skills/commit/AGENTS.md", "antigravity", Skill},
	} {
		t.Run(testCase.relative, func(t *testing.T) {
			setting, found := Match(rows, testCase.relative)
			if !found || setting.Row != testCase.row || setting.Kind != testCase.kind || setting.Path != testCase.relative {
				t.Fatalf("%+v found %v", setting, found)
			}
		})
	}
	for _, relative := range []string{"main.go", "docs/rules/style.md", ".agents/rules/old/style.md", ".agents/rules/notes.txt", ".claudeignore", "docs/AGENTS.md.bak", "services/CLAUDE.md"} {
		t.Run("not named: "+relative, func(t *testing.T) {
			setting, found := Match(rows, relative)
			if found {
				t.Fatalf("%+v", setting)
			}
		})
	}
	t.Run("the format of a family's converter", func(t *testing.T) {
		antigravityRule, _ := Match(rows, ".agents/rules/style.md")
		windsurfRule, _ := Match(rows, ".windsurf/rules/style.md")
		agentsFile, _ := Match(rows, "AGENTS.md")
		claudeRule, _ := Match(rows, ".claude/rules/go.md")
		if antigravityRule.Format != WindsurfFormat || windsurfRule.Format != WindsurfFormat || agentsFile.Format != AgentsMarkdownFormat || claudeRule.Format != "claude-code" {
			t.Fatalf("%+v %+v %+v %+v", antigravityRule, windsurfRule, agentsFile, claudeRule)
		}
	})
}

func TestRoots(t *testing.T) {
	roots := Roots(append([]Row{claudeCode}, Known()...))
	expected := ".agent/rules,.agent/skills,.agent/workflows,.agents/rules,.agents/skills,.agents/workflows,.claude,.devin/global_rules.md,.devin/rules,.devin/skills,.devin/workflows,.mcp.json,.windsurf/global_rules.md,.windsurf/rules,.windsurf/skills,.windsurf/workflows,.windsurfrules,AGENT.md,AGENTS.local.md,AGENTS.md,CLAUDE.local.md,CLAUDE.md,_agent/rules,_agent/skills,_agent/workflows,_agents/rules,_agents/skills,_agents/workflows"
	if strings.Join(roots, ",") != expected {
		t.Fatalf("roots %s", strings.Join(roots, ","))
	}
}
