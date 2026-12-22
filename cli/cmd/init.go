package cmd

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"github.com/spf13/cobra"

	"ws/internal/config"
	"ws/internal/terminal"
)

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
	p := &config.Project{Name: name, Root: root, Editor: firstOnPath("code", "nvim", "vim"), URL: guess.URL}
	runCmd := guess.Cmd
	in := bufio.NewReader(os.Stdin)

	if !initYes {
		p.Name = ask(in, "Workspace name", p.Name)
	}
	path, err := config.Path(p.Name)
	if err != nil {
		return err
	}
	if _, err := os.Stat(path); err == nil && !initForce {
		return fmt.Errorf("%s already exists (use --force to overwrite)", path)
	}

	if !initYes {
		p.Editor = ask(in, "Editor (code, nvim, vim, idea ...)", p.Editor)
		runCmd = ask(in, "Run command", runCmd)
		p.URL = ask(in, "URL to open", p.URL)
		p.Browser = ask(in, "Browser (empty = system default)", "")
	}
	if runCmd != "" {
		p.Run = []config.Service{{Name: "app", Cmd: runCmd, Dir: "."}}
	}

	saved, err := config.Save(p)
	if err != nil {
		return err
	}
	terminal.Successf("created %s", saved)
	terminal.Infof("start it with: ws start %s", p.Name)
	return nil
}

// ask prints a prompt and returns the answer, the default on Enter, or "" for "-".
func ask(in *bufio.Reader, label, def string) string {
	if def != "" {
		fmt.Printf("%s [%s]: ", label, def)
	} else {
		fmt.Printf("%s: ", label)
	}
	line, _ := in.ReadString('\n')
	line = strings.TrimSpace(line)
	switch line {
	case "":
		return def
	case "-":
		return ""
	}
	return line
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
