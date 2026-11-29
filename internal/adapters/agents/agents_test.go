package agents

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/Danidani23/agents-rein/internal/adapters/execute"
)

func TestCatalogue(t *testing.T) {
	t.Run("an agent is installed when its command is on the caller's PATH", func(t *testing.T) {
		folder := t.TempDir()
		// Windows runs a command only by an ending such as .exe
		command := "codex"
		if runtime.GOOS == "windows" {
			command += ".exe"
		}
		err := os.WriteFile(filepath.Join(folder, command), []byte("#!/bin/sh\n"), 0o755)
		if err != nil {
			t.Fatalf("command: %v", err)
		}
		listed := Catalogue{Runner: execute.NewRunner([]string{"PATH=" + folder})}.Known()
		installed := map[string]bool{}
		var names []string
		for _, agent := range listed {
			installed[agent.Name] = agent.Installed
			names = append(names, agent.Name)
		}
		if len(listed) != 6 || names[0] != "claude-code" || !installed["codex"] || installed["claude-code"] || installed["cursor"] {
			t.Fatalf("listed %+v", listed)
		}
	})
}
