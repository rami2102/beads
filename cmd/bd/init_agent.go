package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/steveyegge/beads/internal/ui"
)

// agentWarningSection contains critical warnings for AI agents to avoid hanging
const agentWarningSection = `
## Agent Warning: Interactive Commands

**DO NOT use ` + "`bd edit`" + `** - it opens an interactive editor ($EDITOR) which AI agents cannot use.

Use ` + "`bd update`" + ` with flags instead:
` + "```bash" + `
bd update <id> --description "new description"
bd update <id> --title "new title"
bd update <id> --design "design notes"
bd update <id> --notes "additional notes"
bd update <id> --acceptance "acceptance criteria"
` + "```" + `
`

// nonInteractiveSection contains guidance to prevent agents from hanging on shell prompts
const nonInteractiveSection = `
## Non-Interactive Shell Commands

**ALWAYS use non-interactive flags** with file operations to avoid hanging on confirmation prompts.

` + "```bash" + `
cp -f source dest           # NOT: cp source dest
mv -f source dest           # NOT: mv source dest
rm -f file                  # NOT: rm file
rm -rf directory            # NOT: rm -r directory
` + "```" + `

Other commands that may prompt:
- ` + "`apt-get`" + ` - use ` + "`-y`" + ` flag
- ` + "`ssh`" + `/` + "`scp`" + ` - use ` + "`-o BatchMode=yes`" + `
`

// landingThePlaneSection is the "landing the plane" instructions for AI agents
// This gets appended to AGENTS.md and @AGENTS.md during bd init
const landingThePlaneSection = `
## Landing the Plane (Session Completion)

**When ending a work session**, you MUST complete ALL steps below. Work is NOT complete until ` + "`git push`" + ` succeeds.

**MANDATORY WORKFLOW:**

1. **File issues for remaining work** - Create issues for anything that needs follow-up
2. **Run quality gates** (if code changed) - Tests, linters, builds
3. **Update issue status** - Close finished work, update in-progress items
4. **PUSH TO REMOTE** - This is MANDATORY:
   ` + "```bash" + `
   git pull --rebase
   bd sync
   git push
   git status  # MUST show "up to date with origin"
   ` + "```" + `
5. **Clean up** - Clear stashes, prune remote branches
6. **Verify** - All changes committed AND pushed
7. **Hand off** - Provide context for next session

**CRITICAL RULES:**
- Work is NOT complete until ` + "`git push`" + ` succeeds
- NEVER stop before pushing - that leaves work stranded locally
- NEVER say "ready to push when you are" - YOU must push
- If push fails, resolve and retry until it succeeds
`

// addAgentInstructions adds comprehensive agent instructions to AGENTS.md during bd init.
// This creates or updates AGENTS.md with all sections AI agents need:
//   - Issue tracking workflow (bd ready/show/update/close/sync)
//   - Issue creation and dependency commands
//   - Agent warning about interactive commands (bd edit)
//   - Non-interactive shell command guidance
//   - Landing the Plane session completion workflow
//   - Pointer to bd prime for extended context
func addAgentInstructions(verbose bool) {
	// File to update (AGENTS.md is the standard comprehensive documentation file)
	agentFile := "AGENTS.md"

	if err := updateAgentFile(agentFile, verbose); err != nil {
		// Non-fatal - continue with other files
		if verbose {
			fmt.Fprintf(os.Stderr, "Warning: failed to update %s: %v\n", agentFile, err)
		}
	}
}

// updateAgentFile creates or updates an agent instructions file with bd agent sections.
// When creating a new file, writes a comprehensive AGENTS.md.
// When updating an existing file, appends only the missing sections.
func updateAgentFile(filename string, verbose bool) error {
	// Check if file exists
	//nolint:gosec // G304: filename comes from hardcoded list in addAgentInstructions
	content, err := os.ReadFile(filename)
	if os.IsNotExist(err) {
		// File doesn't exist - create comprehensive agent instructions
		newContent := `# Agent Instructions

This project uses **bd** (beads) for all issue tracking. Do not use markdown TODOs or other task systems.

## Issue Tracking with bd

**Workflow (use this every session):**
` + "```bash" + `
bd ready                                  # Find unblocked work
bd show <id>                              # Read issue context
bd update <id> --status=in_progress       # Claim it
# ... do the work ...
bd close <id> --reason="what was done"    # Complete it
bd sync                                   # Sync to git (run at session end)
` + "```" + `

**Creating issues:**
` + "```bash" + `
bd create --title="Fix X" --type=task --priority=2    # types: task|bug|feature|epic
# Priority: 0=critical 1=high 2=medium 3=low 4=backlog
` + "```" + `

**Dependencies (direction = "X needs Y"):**
` + "```bash" + `
bd dep add <issue> <depends-on>           # issue depends on depends-on
bd blocked                                # Show all blocked issues
` + "```" + `

**Other useful commands:** ` + "`bd list --status=open`" + `, ` + "`bd stats`" + `, ` + "`bd doctor`" + `

**Run ` + "`bd prime`" + ` for extended workflow context** (optional, ~80 lines).
` + agentWarningSection + nonInteractiveSection + landingThePlaneSection

		// #nosec G306 - markdown needs to be readable
		if err := os.WriteFile(filename, []byte(newContent), 0644); err != nil {
			return fmt.Errorf("failed to create %s: %w", filename, err)
		}
		if verbose {
			fmt.Printf("  %s Created %s with bd agent instructions\n", ui.RenderPass("✓"), filename)
		}
		return nil
	} else if err != nil {
		return fmt.Errorf("failed to read %s: %w", filename, err)
	}

	// File exists - append any missing sections
	existingContent := string(content)
	updated := false

	// Ensure content ends with newline before appending
	if !strings.HasSuffix(existingContent, "\n") {
		existingContent += "\n"
	}

	// Check and append agent warning section
	if !strings.Contains(existingContent, "DO NOT use") || !strings.Contains(existingContent, "bd edit") {
		existingContent += agentWarningSection
		updated = true
		if verbose {
			fmt.Printf("  %s Added agent warning (bd edit) to %s\n", ui.RenderPass("✓"), filename)
		}
	}

	// Check and append non-interactive shell section
	if !strings.Contains(existingContent, "Non-Interactive Shell") && !strings.Contains(existingContent, "non-interactive flags") {
		existingContent += nonInteractiveSection
		updated = true
		if verbose {
			fmt.Printf("  %s Added non-interactive shell guidance to %s\n", ui.RenderPass("✓"), filename)
		}
	}

	// Check and append landing the plane section
	if !strings.Contains(existingContent, "Landing the Plane") {
		existingContent += landingThePlaneSection
		updated = true
		if verbose {
			fmt.Printf("  %s Added landing-the-plane instructions to %s\n", ui.RenderPass("✓"), filename)
		}
	}

	if !updated {
		if verbose {
			fmt.Printf("  %s already has bd agent instructions\n", filename)
		}
		return nil
	}

	// #nosec G306 - markdown needs to be readable
	if err := os.WriteFile(filename, []byte(existingContent), 0644); err != nil {
		return fmt.Errorf("failed to update %s: %w", filename, err)
	}
	return nil
}

// setupClaudeSettings creates or updates .claude/settings.local.json with onboard instruction
func setupClaudeSettings(verbose bool) error {
	claudeDir := ".claude"
	settingsPath := filepath.Join(claudeDir, "settings.local.json")

	// Create .claude directory if it doesn't exist
	if err := os.MkdirAll(claudeDir, 0755); err != nil {
		return fmt.Errorf("failed to create .claude directory: %w", err)
	}

	// Check if settings.local.json already exists
	var existingSettings map[string]interface{}
	// #nosec G304 - user config path
	if content, err := os.ReadFile(settingsPath); err == nil {
		if err := json.Unmarshal(content, &existingSettings); err != nil {
			// Don't silently overwrite - the user has a file with invalid JSON
			// that likely contains important settings they don't want to lose
			return fmt.Errorf("existing %s contains invalid JSON: %w\nPlease fix the JSON syntax manually before running bd init", settingsPath, err)
		}
	} else if !os.IsNotExist(err) {
		// File exists but couldn't be read (permissions issue, etc.)
		return fmt.Errorf("failed to read existing %s: %w", settingsPath, err)
	} else {
		// File doesn't exist - create new empty settings
		existingSettings = make(map[string]interface{})
	}

	// Add or update the prompt with onboard instruction
	onboardPrompt := "Before starting any work, run 'bd onboard' to understand the current project state and available issues."

	// Check if prompt already contains onboard instruction
	if promptValue, exists := existingSettings["prompt"]; exists {
		if promptStr, ok := promptValue.(string); ok {
			if strings.Contains(promptStr, "bd onboard") {
				if verbose {
					fmt.Printf("Claude settings already configured with bd onboard instruction\n")
				}
				return nil
			}
			// Update existing prompt to include onboard instruction
			existingSettings["prompt"] = promptStr + "\n\n" + onboardPrompt
		} else {
			// Existing prompt is not a string, replace it
			existingSettings["prompt"] = onboardPrompt
		}
	} else {
		// Add new prompt with onboard instruction
		existingSettings["prompt"] = onboardPrompt
	}

	// Write updated settings
	updatedContent, err := json.MarshalIndent(existingSettings, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal settings JSON: %w", err)
	}

	// #nosec G306 - config file needs 0644
	if err := os.WriteFile(settingsPath, updatedContent, 0644); err != nil {
		return fmt.Errorf("failed to write claude settings: %w", err)
	}

	if verbose {
		fmt.Printf("Configured Claude settings with bd onboard instruction\n")
	}

	return nil
}
