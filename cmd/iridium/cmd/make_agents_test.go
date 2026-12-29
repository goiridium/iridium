package cmd

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/goiridium/iridium"
)

func executeCmd(t *testing.T, c interface {
	SetArgs([]string)
	SetOut(io.Writer)
	SetErr(io.Writer)
	Execute() error
}, args ...string) error {
	t.Helper()
	c.SetArgs(args)
	c.SetOut(io.Discard)
	c.SetErr(io.Discard)
	return c.Execute()
}

func resetFlag(t *testing.T, flags interface{ Set(string, string) error }, name, value string) {
	t.Helper()
	t.Cleanup(func() {
		if err := flags.Set(name, value); err != nil {
			t.Error(err)
		}
	})
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// make:agents writes the guide and a CLAUDE.md that imports it at the root of
// the module, even when pointed at a directory inside it.
func TestMakeAgentsWritesTheGuideAtTheModuleRoot(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "go.mod"), "module example.com/app\n")
	sub := filepath.Join(dir, "internal", "admin")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	resetFlag(t, MakeAgentsCmd.Flags(), "force", "false")
	if err := executeCmd(t, MakeAgentsCmd, sub); err != nil {
		t.Fatal(err)
	}
	agents := readFile(t, filepath.Join(dir, "AGENTS.md"))
	if !strings.HasSuffix(agents, iridium.AgentsGuide) || !strings.HasPrefix(agents, "<!-- Written by `iridium make:agents`") {
		t.Errorf("AGENTS.md is not the embedded guide under a provenance header:\n%.300s", agents)
	}
	if claude := readFile(t, filepath.Join(dir, "CLAUDE.md")); !strings.Contains(claude, "\n@AGENTS.md\n") {
		t.Errorf("CLAUDE.md does not import AGENTS.md:\n%s", claude)
	}
	if _, err := os.Stat(filepath.Join(sub, "AGENTS.md")); err == nil {
		t.Error("AGENTS.md was written below the module root")
	}
}

// An app's own AGENTS.md and CLAUDE.md are kept: the guide goes beside them
// with a warning, and --force overwrites them instead.
func TestMakeAgentsWritesBesideExistingFilesWithoutForce(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "AGENTS.md"), "mine\n")
	writeFile(t, filepath.Join(dir, "CLAUDE.md"), "also mine\n")
	resetFlag(t, MakeAgentsCmd.Flags(), "force", "false")

	var out strings.Builder
	MakeAgentsCmd.SetArgs([]string{dir})
	MakeAgentsCmd.SetOut(&out)
	t.Cleanup(func() { MakeAgentsCmd.SetOut(nil) })
	if err := MakeAgentsCmd.Execute(); err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, filepath.Join(dir, "AGENTS.md")); got != "mine\n" {
		t.Errorf("AGENTS.md was overwritten without --force: %.80s", got)
	}
	if got := readFile(t, filepath.Join(dir, "CLAUDE.md")); got != "also mine\n" {
		t.Errorf("CLAUDE.md was overwritten without --force: %.80s", got)
	}
	if got := readFile(t, filepath.Join(dir, "iridium_agents.md")); !strings.HasSuffix(got, iridium.AgentsGuide) {
		t.Errorf("iridium_agents.md is not the guide: %.80s", got)
	}
	if got := readFile(t, filepath.Join(dir, "iridium_claude.md")); !strings.Contains(got, "\n@iridium_agents.md\n") {
		t.Errorf("iridium_claude.md does not import iridium_agents.md: %q", got)
	}
	for _, warning := range []string{"AGENTS.md already exists", "CLAUDE.md already exists", `"@iridium_agents.md"`} {
		if !strings.Contains(out.String(), warning) {
			t.Errorf("output lacks %q:\n%s", warning, out.String())
		}
	}

	if err := executeCmd(t, MakeAgentsCmd, dir, "--force"); err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, filepath.Join(dir, "AGENTS.md")); !strings.HasSuffix(got, iridium.AgentsGuide) {
		t.Errorf("--force did not replace AGENTS.md: %.80s", got)
	}
	if got := readFile(t, filepath.Join(dir, "CLAUDE.md")); got != claudeGuide("AGENTS.md") {
		t.Errorf("--force did not replace CLAUDE.md: %q", got)
	}
}

// With only the app's AGENTS.md present, the new CLAUDE.md imports it as well
// as the guide, so Claude Code keeps reading the app's own instructions.
func TestMakeAgentsNewClaudeImportsTheAppsAgentsFile(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "AGENTS.md"), "mine\n")
	resetFlag(t, MakeAgentsCmd.Flags(), "force", "false")
	if err := executeCmd(t, MakeAgentsCmd, dir); err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, filepath.Join(dir, "CLAUDE.md")); got != claudeGuide("AGENTS.md", "iridium_agents.md") {
		t.Errorf("CLAUDE.md = %q", got)
	}
	if _, err := os.Stat(filepath.Join(dir, "iridium_claude.md")); err == nil {
		t.Error("iridium_claude.md written although CLAUDE.md was free")
	}
}

// Many repositories make CLAUDE.md a link to AGENTS.md, or the other way
// round. --force wrote the guide, then wrote CLAUDE.md through the link, over
// it: the one file left held only "@AGENTS.md", importing itself, and both
// were reported written. The guide stays, and the link with it.
func TestMakeAgentsForceKeepsTheGuideWhenClaudeLinksToAgents(t *testing.T) {
	for name, link := range map[string][2]string{
		"CLAUDE.md links to AGENTS.md": {"AGENTS.md", "CLAUDE.md"},
		"AGENTS.md links to CLAUDE.md": {"CLAUDE.md", "AGENTS.md"},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			target, linked := link[0], link[1]
			writeFile(t, filepath.Join(dir, target), "Our rules.\n")
			if err := os.Symlink(target, filepath.Join(dir, linked)); err != nil {
				t.Skipf("can't make a link here: %v", err)
			}
			resetFlag(t, MakeAgentsCmd.Flags(), "force", "false")
			if err := executeCmd(t, MakeAgentsCmd, dir, "--force"); err != nil {
				t.Fatal(err)
			}
			for _, file := range []string{"AGENTS.md", "CLAUDE.md"} {
				if got := readFile(t, filepath.Join(dir, file)); !strings.HasSuffix(got, iridium.AgentsGuide) {
					t.Errorf("%s reads %.80q, want the guide", file, got)
				}
			}
			if info, err := os.Lstat(filepath.Join(dir, linked)); err != nil || info.Mode()&os.ModeSymlink == 0 {
				t.Errorf("%s is no longer a link: %v", linked, err)
			}
		})
	}
}

// After an upgrade, make:agents took the guide it had written itself for the
// app's own AGENTS.md, and put the new one beside it: agents went on reading
// the old one, or both. It replaces its own, and says from which release.
func TestMakeAgentsReplacesTheGuideItWrote(t *testing.T) {
	dir := t.TempDir()
	old := "<!-- Written by `iridium make:agents` from Iridium v0.3.0-alpha.9. Rerun it with --force after upgrading Iridium. -->\n\n# The old guide\n"
	writeFile(t, filepath.Join(dir, "AGENTS.md"), old)
	claude := "@AGENTS.md\n\nOur own rules.\n"
	writeFile(t, filepath.Join(dir, "CLAUDE.md"), claude)
	resetFlag(t, MakeAgentsCmd.Flags(), "force", "false")

	run := func() string {
		t.Helper()
		var out strings.Builder
		MakeAgentsCmd.SetArgs([]string{dir})
		MakeAgentsCmd.SetOut(&out)
		t.Cleanup(func() { MakeAgentsCmd.SetOut(nil) })
		if err := MakeAgentsCmd.Execute(); err != nil {
			t.Fatal(err)
		}
		return out.String()
	}
	if out := run(); !strings.Contains(out, "v0.3.0-alpha.9") || strings.Contains(out, "⚠️") {
		t.Errorf("the output doesn't name the release replaced, or warns:\n%s", out)
	}
	// The guide this release wrote is its own too.
	if out := run(); strings.Contains(out, "⚠️") {
		t.Errorf("the output warns about the guide it has just written:\n%s", out)
	}
	if got := readFile(t, filepath.Join(dir, "AGENTS.md")); !strings.HasSuffix(got, iridium.AgentsGuide) {
		t.Errorf("AGENTS.md is not this release's guide: %.200s", got)
	}
	if got := readFile(t, filepath.Join(dir, "CLAUDE.md")); got != claude {
		t.Errorf("CLAUDE.md was changed: %q", got)
	}
	for _, name := range []string{"iridium_agents.md", "iridium_claude.md"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err == nil {
			t.Errorf("%s was written beside Iridium's own AGENTS.md", name)
		}
	}
}

// A CLAUDE.md that already imports the guide needs no iridium_claude.md.
// Claude Code reads an import with ./ the same, and make:agents missed it.
func TestMakeAgentsLeavesAClaudeFileThatImportsTheGuide(t *testing.T) {
	for _, line := range []string{"@AGENTS.md", "@./AGENTS.md"} {
		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, "CLAUDE.md"), "Ours.\n"+line+"\n")
		resetFlag(t, MakeAgentsCmd.Flags(), "force", "false")
		if err := executeCmd(t, MakeAgentsCmd, dir); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(filepath.Join(dir, "iridium_claude.md")); err == nil {
			t.Errorf("iridium_claude.md written although CLAUDE.md imports the guide with %s", line)
		}
	}
}

// init writes the guide by default and leaves it out with --agents=false.
func TestInitWritesTheAgentGuideUnlessToldNot(t *testing.T) {
	resetFlag(t, InitCmd.Flags(), "agents", "true")
	pretendTerminal(t, false)

	with := filepath.Join(t.TempDir(), "app")
	if err := executeCmd(t, InitCmd, with); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"AGENTS.md", "CLAUDE.md"} {
		if _, err := os.Stat(filepath.Join(with, name)); err != nil {
			t.Errorf("init did not write %s: %v", name, err)
		}
	}

	without := filepath.Join(t.TempDir(), "app")
	if err := executeCmd(t, InitCmd, without, "--agents=false"); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"AGENTS.md", "CLAUDE.md"} {
		if _, err := os.Stat(filepath.Join(without, name)); err == nil {
			t.Errorf("init --agents=false wrote %s", name)
		}
	}
}

// The copy written into an app must not link to files only this repository has.
func TestAgentsGuideHasNoRepositoryRelativeLinks(t *testing.T) {
	for _, link := range []string{"](MAINTAINING.md)", "](AUDIT", "](docs/", "](./"} {
		if strings.Contains(iridium.AgentsGuide, link) {
			t.Errorf("AGENTS.md links %q, which breaks once it is copied into an app", link)
		}
	}
}

func pretendTerminal(t *testing.T, terminal bool) {
	t.Helper()
	old := stdinIsTerminal
	stdinIsTerminal = func() bool { return terminal }
	t.Cleanup(func() { stdinIsTerminal = old })
}

// At a terminal init asks; Enter means yes, "n" means no, and the flag answers
// without asking.
func TestInitAsksAboutTheAgentGuide(t *testing.T) {
	pretendTerminal(t, true)
	t.Cleanup(func() {
		InitCmd.SetIn(nil)
		InitCmd.SetOut(nil)
		InitCmd.Flags().Lookup("agents").Changed = false
	})
	resetFlag(t, InitCmd.Flags(), "agents", "true")

	for _, tc := range []struct {
		name, answer string
		flag         []string
		asked, wrote bool
	}{
		{"enter", "\n", nil, true, true},
		{"yes", "y\n", nil, true, true},
		{"no", "n\n", nil, true, false},
		{"no input", "", nil, true, true},
		{"flag", "", []string{"--agents=false"}, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			InitCmd.Flags().Lookup("agents").Changed = false
			if err := InitCmd.Flags().Set("agents", "true"); err != nil {
				t.Fatal(err)
			}
			InitCmd.Flags().Lookup("agents").Changed = false
			project := filepath.Join(t.TempDir(), "app")
			var out strings.Builder
			InitCmd.SetIn(strings.NewReader(tc.answer))
			InitCmd.SetOut(&out)
			InitCmd.SetErr(io.Discard)
			InitCmd.SetArgs(append([]string{project}, tc.flag...))
			if err := InitCmd.Execute(); err != nil {
				t.Fatal(err)
			}
			if asked := strings.Contains(out.String(), "[Y/n]"); asked != tc.asked {
				t.Errorf("asked = %v, want %v:\n%s", asked, tc.asked, out.String())
			}
			_, err := os.Stat(filepath.Join(project, "AGENTS.md"))
			if wrote := err == nil; wrote != tc.wrote {
				t.Errorf("wrote AGENTS.md = %v, want %v", wrote, tc.wrote)
			}
		})
	}
}

// init asked the agents question, then failed because admin_panel.go already
// existed. It refuses first now, without asking.
func TestInitRefusesAnExistingPanelBeforeAsking(t *testing.T) {
	pretendTerminal(t, true)
	t.Cleanup(func() {
		InitCmd.SetIn(nil)
		InitCmd.SetOut(nil)
		InitCmd.Flags().Lookup("agents").Changed = false
	})
	resetFlag(t, InitCmd.Flags(), "agents", "true")
	InitCmd.Flags().Lookup("agents").Changed = false

	project := filepath.Join(t.TempDir(), "app")
	panelFile := filepath.Join(project, "panels", "admin_panel.go")
	writeFile(t, panelFile, "package panels\n")
	var out strings.Builder
	InitCmd.SetIn(strings.NewReader("y\n"))
	InitCmd.SetOut(&out)
	InitCmd.SetErr(io.Discard)
	InitCmd.SetArgs([]string{project})
	err := InitCmd.Execute()
	if err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("init over an existing panel: err = %v, want \"already exists\"", err)
	}
	if strings.Contains(out.String(), "[Y/n]") {
		t.Errorf("init asked the agents question before refusing:\n%s", out.String())
	}
	if _, err := os.Stat(filepath.Join(project, "AGENTS.md")); err == nil {
		t.Error("init wrote AGENTS.md although it refused")
	}
}
