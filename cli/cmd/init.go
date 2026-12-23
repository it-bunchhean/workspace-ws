package cmd

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"charm.land/huh/v2"
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"

	"ws/internal/config"
	"ws/internal/terminal"
)

// summaryWidth is the width of the longest summary label ("command", "browser").
const summaryWidth = 0

// errInitCancelled is the one message used whenever the user backs out.
var errInitCancelled = errors.New("cancelled")

var (
	initYes   bool
	initForce bool
)

var initCmd = &cobra.Command{
	Use:   "init [name]",
	Short: "Create a workspace for the current folder",
	Long: `Run this inside a project folder. ws looks at the files there (package.json,
pom.xml, go.mod, ...), suggests how to run the project, and asks a few questions.
Press Enter to accept a suggestion, or type - to leave a value empty.`,
	Args: cobra.MaximumNArgs(1),
	RunE: runInit,
}

func init() {
	initCmd.Flags().BoolVarP(&initYes, "yes", "y", false, "accept the detected defaults without asking")
	initCmd.Flags().BoolVar(&initForce, "force", false, "overwrite an existing workspace")
	rootCmd.AddCommand(initCmd)
}

func runInit(cmd *cobra.Command, args []string) error {
	root, err := os.Getwd()
	if err != nil {
		return err
	}

	guess := detect(root)

	name := sanitize(filepath.Base(root))
	if len(args) == 1 {
		name = args[0]
	}

	p := &config.Project{
		Name:   name,
		Root:   root,
		Editor: firstOnPath("code", "nvim", "vim", "idea"),
		URL:    guess.URL,
	}

	runCmd := guess.Cmd

	if !initYes && (!isTerminal(os.Stdin) || !isTerminal(os.Stdout)) {
		return errors.New("interactive init requires a terminal; pass -y to use detected defaults")
	}

	// Welcome
	if !initYes {
		terminal.Header(
			"Workspace Manager",
			"Configure your local development environment.",
		)

		terminal.Hintf("Project directory: %s", displayPath(root))
		// terminal.Hintf("Press Ctrl+C to cancel.")
	}

	// 1. Project configuration
	if !initYes {
		initGap()
		terminal.Step(1, 4, "Project configuration")
		terminal.Section("Workspace name")

		if len(args) == 1 {
			terminal.Hintf("Name from the command line: %s", p.Name)
		} else {
			terminal.Hintf("Choose a short name to use with ws start.")

			if err := terminal.Input("", &p.Name, p.Name); err != nil {
				return promptError(err)
			}
			p.Name = strings.TrimSpace(p.Name)
			if p.Name == "" { // field was cleared: fall back to the suggestion
				p.Name = name
			}
		}
	}

	path, err := config.Path(p.Name)
	if err != nil {
		return err
	}

	if _, err := os.Stat(path); err == nil && !initForce {
		return fmt.Errorf("%s already exists (use --force to overwrite)", path)
	}

	// 2. Development environment
	if !initYes {
		initGap()
		terminal.Step(2, 4, "Development environment")
		terminal.Section("Editor")
		terminal.Hintf("Choose the editor that opens your project.")

		if err := chooseEditor(&p.Editor); err != nil {
			return promptError(err)
		}

		terminal.Section("Start command")
		if runCmd != "" {
			terminal.Hintf("Detected command: %s", runCmd)
		} else {
			terminal.Hintf("No command detected. Type - to leave it empty.")
		}

		if err := terminal.Input("", &runCmd, "npm run dev"); err != nil {
			return promptError(err)
		}
		runCmd = strings.TrimSpace(runCmd)
	}

	// 3. Browser configuration
	if !initYes {
		initGap()
		terminal.Step(3, 4, "Browser configuration")
		terminal.Section("Browser")
		terminal.Hintf("Choose the browser that opens your app.")

		if err := chooseBrowser(&p.Browser); err != nil {
			return promptError(err)
		}

		terminal.Section("App URL")
		terminal.Hintf("Opened in the browser after your services start.")

		if err := terminal.Input("", &p.URL, "http://localhost:3000"); err != nil {
			return promptError(err)
		}
		p.URL = strings.TrimSpace(p.URL)
	}

	// Build service configuration
	if runCmd != "" {
		p.Run = []config.Service{
			{
				Name: "app",
				Cmd:  runCmd,
				Dir:  ".",
			},
		}
	}

	// 4. Review configuration
	if !initYes {
		initGap()
		terminal.Step(4, 4, "Review configuration")

		// Generate the actual YAML before saving.
		data, err := yaml.Marshal(p)
		if err != nil {
			return fmt.Errorf("generate configuration preview: %w", err)
		}

		terminal.PreviewYAML(string(data))

		fmt.Println()
		terminal.Section("Confirmation")

		confirmed := true

		if err := terminal.Confirm("  Save this configuration?", &confirmed); err != nil {
			return promptError(err)
		}

		if !confirmed {
			return errInitCancelled
		}
	}

	// Save configuration
	saved, err := config.Save(p)
	if err != nil {
		return err
	}

	if !initYes {
		initGap() // the last prompt erased itself, so leave one line before the result
	}

	terminal.Successf("Workspace created successfully.")

	terminal.Hintf("Configuration: %s", displayPath(saved))

	fmt.Println()
	terminal.Section("Next steps")
	terminal.Hintf("ws start %s", p.Name)
	terminal.Hintf("ws list")

	return nil
}

// initGap prints the one blank line that separates steps.
func initGap() { fmt.Println() }

// orDefault returns fallback when s is empty, so the summary never shows a blank value.
func orDefault(s, fallback string) string {
	if s == "" {
		return fallback
	}
	return s
}

func isTerminal(f *os.File) bool {
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

func chooseEditor(value *string) error {
	selected := *value
	if selected == "" {
		selected = "other"
	}
	options := []huh.Option[string]{
		huh.NewOption("nvim"+optionHint("nvim", *value), "nvim"),
		huh.NewOption("code"+optionHint("code", *value), "code"),
		huh.NewOption("vim"+optionHint("vim", *value), "vim"),
		huh.NewOption("idea"+optionHint("idea", *value), "idea"),
		huh.NewOption("other", "other"),
	}
	if err := terminal.Select("", &selected, options...); err != nil {
		return err
	}
	if selected != "other" {
		*value = selected
		return nil
	}

	// "other": give the extra input its own label and hint, like every other field
	terminal.Section("Editor command")
	terminal.Hintf("Type the command that opens your editor. Type - to leave it empty.")

	custom := "  "
	if err := terminal.Input("", &custom, "subl"); err != nil {
		return err
	}
	*value = strings.TrimSpace(custom)
	return nil
}

func chooseBrowser(value *string) error {
	selected := *value
	if selected == "" {
		selected = "system"
	}
	if err := terminal.Select("", &selected,
		huh.NewOption("System default", "system"),
		huh.NewOption("firefox", "firefox"),
		huh.NewOption("chrome", "chrome"),
	); err != nil {
		return err
	}
	if selected == "system" {
		*value = ""
	} else {
		*value = selected
	}
	return nil
}

func editorHint(editor string) string {
	if editor == "" {
		return "other"
	}
	return editor + " (detected)"
}

func optionHint(option, detected string) string {
	if option == detected {
		return " (detected)"
	}
	return ""
}

func promptError(err error) error {
	if errors.Is(err, huh.ErrUserAborted) {
		return errInitCancelled
	}
	return err
}

func displayPath(path string) string {
	if home, err := os.UserHomeDir(); err == nil && strings.HasPrefix(path, home+string(os.PathSeparator)) {
		return "~" + strings.TrimPrefix(path, home)
	}
	return path
}

func firstOnPath(names ...string) string {
	for _, n := range names {
		if _, err := exec.LookPath(n); err == nil {
			return n
		}
	}
	return ""
}

var invalidChars = regexp.MustCompile(`[^A-Za-z0-9._-]+`)

func sanitize(s string) string {
	s = strings.Trim(invalidChars.ReplaceAllString(s, "-"), "-.")
	if s == "" {
		return "workspace"
	}
	return s
}

// guess is a suggested run command and URL for a project.
type guess struct{ Cmd, URL string }

// detect looks at the project files to suggest how to run it.
func detect(dir string) guess {
	has := func(names ...string) bool {
		for _, n := range names {
			if _, err := os.Stat(filepath.Join(dir, n)); err == nil {
				return true
			}
		}
		return false
	}
	switch {
	case has("package.json"):
		return detectNode(dir)
	case has("pom.xml"):
		return guess{"mvn spring-boot:run", "http://localhost:8080"}
	case has("build.gradle", "build.gradle.kts"):
		if runtime.GOOS == "windows" {
			return guess{"gradlew bootRun", "http://localhost:8080"}
		}
		return guess{"./gradlew bootRun", "http://localhost:8080"}
	case has("manage.py"):
		return guess{"python manage.py runserver", "http://localhost:8000"}
	case has("Cargo.toml"):
		return guess{"cargo run", ""}
	case has("go.mod"):
		return guess{"go run .", "http://localhost:8080"}
	case has("docker-compose.yml", "docker-compose.yaml", "compose.yml", "compose.yaml"):
		return guess{"docker compose up", ""}
	}
	return guess{}
}

func detectNode(dir string) guess {
	var pkg struct {
		Scripts map[string]string `json:"scripts"`
	}
	if data, err := os.ReadFile(filepath.Join(dir, "package.json")); err == nil {
		_ = json.Unmarshal(data, &pkg)
	}
	cmd, script := "npm run dev", pkg.Scripts["dev"]
	if script == "" && pkg.Scripts["start"] != "" {
		cmd, script = "npm start", pkg.Scripts["start"]
	}
	port := "3000"
	if strings.Contains(script, "vite") {
		port = "5173"
	}
	return guess{cmd, "http://localhost:" + port}
}
