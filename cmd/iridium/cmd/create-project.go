package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"text/template"

	"github.com/spf13/cobra"
)

// newCmd represents the "new" command
var InitCmd = &cobra.Command{
	Use:   "init [path]",
	Short: "Generate a new Iridium project",
	Long:  `Creates a new Iridium project directory with default folders and boilerplate files.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		projectPath := "./iridium"
		if len(args) > 0 {
			projectPath = args[0]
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

		// Generate admin_panel.go file
		panelFile := filepath.Join(projectPath, "panels", "admin_panel.go")
		if _, err := os.Stat(panelFile); err == nil {
			return fmt.Errorf("file %s already exists", panelFile)
		}

		f, err := os.Create(panelFile)
		if err != nil {
			return fmt.Errorf("failed to create file: %w", err)
		}
		defer f.Close()

		// Template content
		const adminPanelTemplate = `package panels

import "github.com/iridiumgo/iridium/core/panel"

func AdminPanel() *panel.Panel {
	return panel.New("admin").
		Title("Admin Panel").
		Description("The default admin panel.")
}
`

		tmpl, err := template.New("adminPanel").Parse(adminPanelTemplate)
		if err != nil {
			return fmt.Errorf("failed to parse template: %w", err)
		}

		if err := tmpl.Execute(f, nil); err != nil {
			return fmt.Errorf("failed to execute template: %w", err)
		}

		fmt.Printf("✅ New Iridium project created at %s\n", projectPath)
		return nil
	},
}
