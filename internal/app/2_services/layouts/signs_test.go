package layouts

import "testing"

func TestSignOf(t *testing.T) {
	for _, testCase := range []struct {
		name     string
		relative string
		content  string
		sign     string
	}{
		{"a rules folder inside a dot-folder", ".cursor/rules/style.mdc", "Plain text.", "in .cursor/rules"},
		{"such a folder deeper in the project", "packages/web/.windsurf/workflows/deploy.md", "", "in packages/web/.windsurf/workflows"},
		{"a file in a subfolder Antigravity does not read", ".agents/rules/old/style.md", "", "in .agents/rules"},
		{"a commands folder", ".opencode/commands/review.md", "", "in .opencode/commands"},
		{"Cursor's alwaysApply", "docs/conventions.mdc", "---\nalwaysApply: true\n---\nBody.\n", "frontmatter key alwaysApply"},
		{"Copilot's applyTo", "guides/go.instructions.md", "---\napplyTo: \"**/*.go\"\n---\n", "frontmatter key applyTo"},
		{"a trigger", "notes/rule.md", "---\ntrigger: always_on\n---\n", "frontmatter key trigger"},
		{"globs that are not valid YAML", "notes/web.md", "---\ndescription: web\nglobs: *.ts\n---\n", "frontmatter key globs"},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			lookAlike, found := SignOf(testCase.relative, testCase.content)
			if !found || lookAlike.Sign != testCase.sign || lookAlike.Path != testCase.relative {
				t.Fatalf("%+v found %v", lookAlike, found)
			}
		})
	}
	for _, testCase := range []struct {
		name     string
		relative string
		content  string
	}{
		{"a GitHub Actions workflow, which is not Markdown", ".github/workflows/ci.yml", "on: push"},
		{"a rules folder outside a dot-folder", "docs/rules/style.md", ""},
		{"a document with frontmatter agents do not read", "docs/post.md", "---\ntitle: Hello\ntags: [go]\n---\n"},
		{"the key nested, not at the top", "docs/post.md", "---\nmeta:\n  globs: x\n---\n"},
		{"the key in the body, not the frontmatter", "docs/post.md", "Text\n\nglobs: x\n"},
		{"frontmatter that never closes", "docs/post.md", "---\ntrigger: manual\n"},
	} {
		t.Run("no sign: "+testCase.name, func(t *testing.T) {
			lookAlike, found := SignOf(testCase.relative, testCase.content)
			if found {
				t.Fatalf("%+v", lookAlike)
			}
		})
	}
}
