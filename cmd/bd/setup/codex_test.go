package setup

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func newCodexEnvForTest(t *testing.T) codexEnv {
	t.Helper()

	return codexEnv{
		stdout:    &bytes.Buffer{},
		stderr:    &bytes.Buffer{},
		homeDir:   t.TempDir(),
		ensureDir: EnsureDir,
		writeFile: func(path string, data []byte) error {
			return atomicWriteFile(path, data)
		},
		stat:   os.Stat,
		remove: os.Remove,
	}
}

func TestCodexPromptTemplates(t *testing.T) {
	if len(codexPrompts) == 0 {
		t.Fatal("codexPrompts should not be empty")
	}

	for _, prompt := range codexPrompts {
		if !strings.HasPrefix(prompt.content, "---") {
			t.Errorf("%s missing YAML front matter", prompt.name)
		}
		if !strings.Contains(prompt.content, "description:") {
			t.Errorf("%s missing description metadata", prompt.name)
		}
		if !strings.Contains(prompt.content, "argument-hint:") {
			t.Errorf("%s missing argument-hint metadata", prompt.name)
		}
		if !strings.Contains(prompt.content, "bd ") {
			t.Errorf("%s should mention bd commands", prompt.name)
		}
	}
}

func TestInstallCodex(t *testing.T) {
	env := newCodexEnvForTest(t)

	if err := installCodex(env); err != nil {
		t.Fatalf("installCodex failed: %v", err)
	}

	promptsDir := codexPromptsDir(env.homeDir)
	for _, prompt := range codexPrompts {
		path := filepath.Join(promptsDir, prompt.name)
		if !FileExists(path) {
			t.Errorf("prompt file not created: %s", path)
			continue
		}

		data, err := os.ReadFile(path)
		if err != nil {
			t.Errorf("failed to read %s: %v", path, err)
			continue
		}
		if string(data) != prompt.content {
			t.Errorf("prompt file %s content mismatch", path)
		}
	}
}

func TestCheckCodex(t *testing.T) {
	env := newCodexEnvForTest(t)

	if err := installCodex(env); err != nil {
		t.Fatalf("installCodex failed: %v", err)
	}

	if err := checkCodex(env); err != nil {
		t.Fatalf("checkCodex failed: %v", err)
	}
}

func TestRemoveCodex(t *testing.T) {
	env := newCodexEnvForTest(t)

	if err := installCodex(env); err != nil {
		t.Fatalf("installCodex failed: %v", err)
	}

	if err := removeCodex(env); err != nil {
		t.Fatalf("removeCodex failed: %v", err)
	}

	promptsDir := codexPromptsDir(env.homeDir)
	for _, prompt := range codexPrompts {
		path := filepath.Join(promptsDir, prompt.name)
		if FileExists(path) {
			t.Errorf("prompt file should be removed: %s", path)
		}
	}
}
