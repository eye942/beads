package setup

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

var (
	codexEnvProvider       = defaultCodexEnv
	errCodexPromptsMissing = errors.New("codex prompts not installed")
)

type codexEnv struct {
	stdout    io.Writer
	stderr    io.Writer
	homeDir   string
	ensureDir func(string, os.FileMode) error
	writeFile func(string, []byte) error
	stat      func(string) (os.FileInfo, error)
	remove    func(string) error
}

type codexPrompt struct {
	name    string
	content string
}

var codexPrompts = []codexPrompt{
	{
		name: "beads-ready.md",
		content: `---
description: List ready Beads issues.
argument-hint: [ARGS="..."]
---
Run ` + "`bd ready --json $ARGUMENTS`" + ` and summarize ready issues with IDs, titles, and blockers if present.
`,
	},
	{
		name: "beads-show.md",
		content: `---
description: Show details for a Beads issue.
argument-hint: ISSUE_ID
---
Run ` + "`bd show $1 --json`" + ` and summarize status, priority, dependencies, and notes.
`,
	},
	{
		name: "beads-create.md",
		content: `---
description: Create a Beads issue.
argument-hint: TITLE [TYPE=task] [PRIORITY=2] [DESC="..."]
---
Create a Beads issue using ` + "`bd create \"$1\" --json`" + `. If ` + "`TYPE`" + ` is provided, add ` + "`--type $TYPE`" + `.
If ` + "`PRIORITY`" + ` is provided, add ` + "`-p $PRIORITY`" + `. If ` + "`DESC`" + ` is provided, add ` + "`--description \"$DESC\"`" + `.
Summarize the created issue id and title.
`,
	},
	{
		name: "beads-update.md",
		content: `---
description: Update a Beads issue.
argument-hint: ISSUE_ID [STATUS=in_progress] [PRIORITY=2] [NOTES="..."]
---
Update the issue with ` + "`bd update $1 --json`" + `. Add ` + "`--status $STATUS`" + `, ` + "`--priority $PRIORITY`" + `,
and ` + "`--notes \"$NOTES\"`" + ` when those values are provided. Summarize the updated fields.
`,
	},
	{
		name: "beads-close.md",
		content: `---
description: Close a Beads issue with a reason.
argument-hint: ISSUE_ID [REASON="..."]
---
Run ` + "`bd close $1 --json`" + `. If ` + "`REASON`" + ` is provided, add ` + "`--reason \"$REASON\"`" + `. Summarize the closure.
`,
	},
	{
		name: "beads-stats.md",
		content: `---
description: Show Beads project statistics.
argument-hint: [ARGS="..."]
---
Run ` + "`bd stats --json $ARGUMENTS`" + ` and summarize the key totals.
`,
	},
	{
		name: "beads-workflow.md",
		content: `---
description: Show Beads workflow context.
argument-hint: [STEALTH=true]
---
Run ` + "`bd prime`" + ` (or ` + "`bd prime --stealth`" + ` when ` + "`STEALTH=true`" + `) and summarize the workflow guidance.
`,
	},
	{
		name: "beads-sync.md",
		content: `---
description: Force Beads sync (export/import/commit/push).
argument-hint: [ARGS="..."]
---
Run ` + "`bd sync $ARGUMENTS`" + ` and confirm completion.
`,
	},
	{
		name: "beads-init.md",
		content: `---
description: Initialize Beads in the current project.
argument-hint: [ARGS="..."]
---
Run ` + "`bd init $ARGUMENTS`" + ` and summarize next steps.
`,
	},
}

func defaultCodexEnv() (codexEnv, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return codexEnv{}, fmt.Errorf("home directory: %w", err)
	}
	return codexEnv{
		stdout:    os.Stdout,
		stderr:    os.Stderr,
		homeDir:   home,
		ensureDir: EnsureDir,
		writeFile: func(path string, data []byte) error {
			return atomicWriteFile(path, data)
		},
		stat:   os.Stat,
		remove: os.Remove,
	}, nil
}

func codexPromptsDir(home string) string {
	return filepath.Join(home, ".codex", "prompts")
}

// InstallCodex installs Codex CLI custom prompt commands.
func InstallCodex() {
	env, err := codexEnvProvider()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		setupExit(1)
		return
	}
	if err := installCodex(env); err != nil {
		setupExit(1)
	}
}

func installCodex(env codexEnv) error {
	promptsDir := codexPromptsDir(env.homeDir)
	_, _ = fmt.Fprintln(env.stdout, "Installing Codex CLI integration...")

	if err := env.ensureDir(promptsDir, 0o755); err != nil {
		_, _ = fmt.Fprintf(env.stderr, "Error: %v\n", err)
		return err
	}

	for _, prompt := range codexPrompts {
		path := filepath.Join(promptsDir, prompt.name)
		if err := env.writeFile(path, []byte(prompt.content)); err != nil {
			_, _ = fmt.Fprintf(env.stderr, "Error: write prompt: %v\n", err)
			return err
		}
	}

	_, _ = fmt.Fprintln(env.stdout, "\nû Codex CLI integration installed")
	_, _ = fmt.Fprintf(env.stdout, "  Prompts: %s\n", promptsDir)
	_, _ = fmt.Fprintln(env.stdout, "\nUsage (after restarting Codex):")
	_, _ = fmt.Fprintln(env.stdout, "  /prompts:beads-ready")
	_, _ = fmt.Fprintln(env.stdout, "  /prompts:beads-create \"Title\" TYPE=task PRIORITY=2")
	return nil
}

// CheckCodex checks if Codex integration is installed.
func CheckCodex() {
	env, err := codexEnvProvider()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		setupExit(1)
		return
	}
	if err := checkCodex(env); err != nil {
		setupExit(1)
	}
}

func checkCodex(env codexEnv) error {
	promptsDir := codexPromptsDir(env.homeDir)
	var missing []string

	for _, prompt := range codexPrompts {
		path := filepath.Join(promptsDir, prompt.name)
		if _, err := env.stat(path); err != nil {
			if os.IsNotExist(err) {
				missing = append(missing, prompt.name)
				continue
			}
			_, _ = fmt.Fprintf(env.stderr, "Error: %v\n", err)
			return err
		}
	}

	if len(missing) == 0 {
		_, _ = fmt.Fprintf(env.stdout, "û Codex CLI integration installed: %s\n", promptsDir)
		return nil
	}

	_, _ = fmt.Fprintln(env.stdout, "? Codex CLI integration not installed")
	_, _ = fmt.Fprintf(env.stdout, "  Missing prompts: %s\n", strings.Join(missing, ", "))
	_, _ = fmt.Fprintln(env.stdout, "  Run: bd setup codex")
	return errCodexPromptsMissing
}

// RemoveCodex removes Codex CLI custom prompt commands.
func RemoveCodex() {
	env, err := codexEnvProvider()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		setupExit(1)
		return
	}
	if err := removeCodex(env); err != nil {
		setupExit(1)
	}
}

func removeCodex(env codexEnv) error {
	_, _ = fmt.Fprintln(env.stdout, "Removing Codex CLI integration...")

	promptsDir := codexPromptsDir(env.homeDir)
	removed := false

	for _, prompt := range codexPrompts {
		path := filepath.Join(promptsDir, prompt.name)
		if err := env.remove(path); err != nil {
			if os.IsNotExist(err) {
				continue
			}
			_, _ = fmt.Fprintf(env.stderr, "Error: %v\n", err)
			return err
		}
		removed = true
	}

	if !removed {
		_, _ = fmt.Fprintln(env.stdout, "No Codex integration files found")
		return nil
	}

	_ = os.Remove(promptsDir) // best effort cleanup if empty
	_, _ = fmt.Fprintln(env.stdout, "û Removed Codex CLI integration")
	return nil
}
