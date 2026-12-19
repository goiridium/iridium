package cmd

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/goiridium/iridium"
	"github.com/goiridium/iridium/core/version"
	"github.com/spf13/cobra"
)

// claudeGuide is the CLAUDE.md written next to the guide. Claude Code reads
// CLAUDE.md, not AGENTS.md; its @ lines import the named files so both kinds
// of agent read the same instructions.
func claudeGuide(imports ...string) string {
	out := "# Agent instructions\n\n"
	for _, name := range imports {
		out += "@" + name + "\n"
	}
	return out
}

// MakeAgentsCmd writes the agent guide into an app's repository.
var MakeAgentsCmd = &cobra.Command{
	Use:   "make:agents [path]",
	Short: "Write AGENTS.md and CLAUDE.md, the guide for agents building with Iridium",
	Long: `Writes AGENTS.md, Iridium's guide for coding agents building an app with it, and a
CLAUDE.md that imports it, into the root of the Go module at path (the current
directory by default).

An AGENTS.md or CLAUDE.md that already exists is kept: the guide goes into
iridium_agents.md or iridium_claude.md beside it instead, with a warning, since
agents only read those once the existing file points at them. --force overwrites
AGENTS.md and CLAUDE.md instead; rerun with it after upgrading Iridium to refresh
the guide. A CLAUDE.md that links to AGENTS.md, or AGENTS.md to it, is left as it
is, since it already reads as the guide.`,
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		path := "."
		if len(args) > 0 {
			path = args[0]
		}
		force, err := cmd.Flags().GetBool("force")
		if err != nil {
			return err
		}
		return writeAgentFiles(cmd.OutOrStdout(), agentsDir(path, path), force)
	},
}

func init() {
	MakeAgentsCmd.Flags().Bool("force", false, "overwrite AGENTS.md and CLAUDE.md instead of writing iridium_agents.md and iridium_claude.md beside them")
}

// agentsDir returns the root of the Go module at or above path, where agents
// look for AGENTS.md, or fallback when path is in no module.
func agentsDir(path, fallback string) string {
	if root, err := moduleRoot(path); err == nil {
		return root
	}
	return fallback
}

// agentsGuide is AGENTS.md as written into an app, headed with the release
// it came from so a stale copy is easy to spot.
func agentsGuide() string {
	return "<!-- Written by `iridium make:agents` from Iridium " + version.String() +
		". Rerun it with --force after upgrading Iridium. -->\n\n" + iridium.AgentsGuide
}

// writeAgentFiles writes the guide into dir as AGENTS.md and a CLAUDE.md that
// imports it. Unless force is set, an existing AGENTS.md or CLAUDE.md is the
// app's own and is kept: the guide goes into iridium_agents.md or
// iridium_claude.md beside it, which agents only read once the app's file
// points at them, so out gets a warning saying how.
func writeAgentFiles(out io.Writer, dir string, force bool) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("failed to create directory %s: %w", dir, err)
	}
	existing := func(name string) (string, bool, error) {
		if force {
			return "", false, nil
		}
		b, err := os.ReadFile(filepath.Join(dir, name))
		if errors.Is(err, fs.ErrNotExist) {
			return "", false, nil
		}
		return string(b), err == nil, err
	}

	agentsName := "AGENTS.md"
	_, hasAgents, err := existing("AGENTS.md")
	if err != nil {
		return err
	}
	if hasAgents {
		agentsName = "iridium_agents.md"
	}
	if err := writeAgentFile(out, dir, agentsName, agentsGuide()); err != nil {
		return err
	}
	if hasAgents {
		fmt.Fprintf(out, "⚠️  AGENTS.md already exists, so the Iridium guide is in %s. Agents may not pick it up:\n"+
			"   add a line to AGENTS.md telling them to read %s.\n", agentsName, agentsName)
	}
	// A CLAUDE.md linked to the guide's file, either way round, already reads
	// as the guide; writing it would put an import of itself over the guide.
	if sameFile(filepath.Join(dir, "CLAUDE.md"), filepath.Join(dir, agentsName)) {
		fmt.Fprintf(out, "CLAUDE.md is %s, through a link; left it as it is\n", agentsName)
		return nil
	}

	theirClaude, hasClaude, err := existing("CLAUDE.md")
	if err != nil {
		return err
	}
	imports := []string{agentsName}
	if hasAgents {
		imports = []string{"AGENTS.md", agentsName}
	}
	if !hasClaude {
		return writeAgentFile(out, dir, "CLAUDE.md", claudeGuide(imports...))
	}
	if strings.Contains(theirClaude, "@"+agentsName) {
		fmt.Fprintf(out, "CLAUDE.md already imports %s; left it as it is\n", agentsName)
		return nil
	}
	if err := writeAgentFile(out, dir, "iridium_claude.md", claudeGuide(agentsName)); err != nil {
		return err
	}
	fmt.Fprintf(out, "⚠️  CLAUDE.md already exists, so Claude Code may not pick up the Iridium guide:\n"+
		"   add the line \"@%s\" to CLAUDE.md (iridium_claude.md shows it).\n", agentsName)
	return nil
}

// sameFile reports whether a and b name one file, as when one links to the
// other.
func sameFile(a, b string) bool {
	infoA, errA := os.Stat(a)
	infoB, errB := os.Stat(b)
	return errA == nil && errB == nil && os.SameFile(infoA, infoB)
}

func writeAgentFile(out io.Writer, dir, name, content string) error {
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		return fmt.Errorf("failed to write %s: %w", path, err)
	}
	fmt.Fprintf(out, "✅ Wrote %s\n", path)
	return nil
}
