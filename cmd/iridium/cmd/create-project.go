package cmd

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/goiridium/iridium/cmd/iridium/templates"
	"github.com/spf13/cobra"
)

// newCmd represents the "new" command
var InitCmd = &cobra.Command{
	Use:   "init [path]",
	Short: "Generate a new Iridium project",
	Long: `Writes path/panels/admin_panel.go (path defaults to ./iridium): the admin
panel, its middleware, login page and user menu. Run it inside a Go module; it
writes no main.go or models.

It also writes AGENTS.md and CLAUDE.md, the guide for coding agents, at the
root of the Go module, keeping any that exist (see make:agents). In a terminal
it asks first; --agents=true or --agents=false answers without asking.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		projectPath := "./iridium"
		// AGENTS.md belongs at the repository root: the module's, or the
		// current directory for the default path, or the path given.
		agentsFallback := "."
		if len(args) > 0 {
			projectPath = args[0]
			agentsFallback = projectPath
		}
		// Refuse before asking anything: answering the agents question
		// only to be told the panel already exists wastes the answer.
		panelFile := filepath.Join(projectPath, "panels", "admin_panel.go")
		if _, err := os.Stat(panelFile); err == nil {
			return fmt.Errorf("file %s already exists", panelFile)
		}

		agents, err := cmd.Flags().GetBool("agents")
		if err != nil {
			return err
		}
		// Without the flag, ask when someone is at the terminal; the
		// answer defaults to yes, as the flag does.
		if !cmd.Flags().Changed("agents") && stdinIsTerminal() {
			agents = askYesNo(cmd.InOrStdin(), cmd.OutOrStdout(),
				"Write AGENTS.md and CLAUDE.md so coding agents know how to build with Iridium?", true)
		}

		// Create directories
		dirs := []string{
			projectPath,
			filepath.Join(projectPath, "panels"),
		}
		for _, d := range dirs {
			if err := os.MkdirAll(d, 0755); err != nil {
				return fmt.Errorf("failed to create directory %s: %w", d, err)
			}
		}

		// Generate admin_panel.go file, unless it appeared since the check.
		f, err := os.OpenFile(panelFile, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if errors.Is(err, fs.ErrExist) {
			return fmt.Errorf("file %s already exists", panelFile)
		}
		if err != nil {
			return fmt.Errorf("failed to create file: %w", err)
		}
		defer f.Close()

		// Template content
		const adminPanelTemplate = templates.AdminPanelTemplate

		tmpl, err := template.New("adminPanel").Parse(adminPanelTemplate)
		if err != nil {
			return fmt.Errorf("failed to parse template: %w", err)
		}

		if err := tmpl.Execute(f, nil); err != nil {
			return fmt.Errorf("failed to execute template: %w", err)
		}

		if agents {
			if err := writeAgentFiles(cmd.OutOrStdout(), agentsDir(projectPath, agentsFallback), false); err != nil {
				return err
			}
		}

		fmt.Printf("✅ New Iridium project created at %s\n", projectPath)
		return nil
	},
}

func init() {
	InitCmd.Flags().Bool("agents", true, "write AGENTS.md and CLAUDE.md, the guide for coding agents, without asking (--agents=false to skip them)")
}

// stdinIsTerminal reports whether someone can answer a question; a variable
// so tests can pretend.
var stdinIsTerminal = func() bool {
	info, err := os.Stdin.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

// askYesNo asks question on out and reads the answer from in. An empty answer,
// or no answer at all, is def.
func askYesNo(in io.Reader, out io.Writer, question string, def bool) bool {
	hint := " [y/N] "
	if def {
		hint = " [Y/n] "
	}
	fmt.Fprint(out, question+hint)
	line, _ := bufio.NewReader(in).ReadString('\n')
	switch strings.ToLower(strings.TrimSpace(line)) {
	case "y", "yes":
		return true
	case "n", "no":
		return false
	default:
		return def
	}
}
