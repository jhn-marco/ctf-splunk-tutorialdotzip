// Package app contains the ticketing workspace: ticket/report storage, the CTF
// engine, write-up generation, Git/portfolio publishing, and their file layout.
package app

import (
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
)

// Config holds every path the app operates on. It is resolved once from the
// environment by LoadConfig and passed into New; the app keeps no package-level
// mutable state.
type Config struct {
	TicketsDir     string
	TicketsRepo    string
	TicketsRepoErr string

	PortfolioDir         string
	PortfolioTemplateDir string
	TutorialDataSrc      string
	CTFQuestionsSrc      string

	CTFContentDir string
	CTFContentErr string
}

// App owns the workspace state and all operations on ticket data.
type App struct {
	cfg    Config
	ctf    *ctfBank
	ctfErr error
	gitMu  sync.Mutex
}

// Error is an operation failure with an HTTP status code.
type Error struct {
	Code    int
	Message string
}

func (e *Error) Error() string { return e.Message }

func httpErr(code int, msg string) error { return &Error{Code: code, Message: msg} }

// LoadConfig resolves directories and source files from the environment.
func LoadConfig() (Config, error) {
	var cfg Config
	dir, err := resolveTicketsDir()
	if err != nil {
		return cfg, err
	}
	info, err := os.Stat(dir)
	if err != nil {
		return cfg, fmt.Errorf("tickets dir %s not found (create it first): %w", dir, err)
	}
	if !info.IsDir() {
		return cfg, fmt.Errorf("tickets path %s is not a directory", dir)
	}
	cfg.TicketsDir = dir

	if root, err := detectRepoRoot(dir); err != nil {
		cfg.TicketsRepoErr = err.Error()
	} else {
		cfg.TicketsRepo = root
	}

	if ctfDir, err := resolveCTFContentDir(); err != nil {
		cfg.CTFContentErr = err.Error()
	} else {
		cfg.CTFContentDir = ctfDir
	}

	resolvePortfolioConfig(&cfg)
	return cfg, nil
}

// New builds an App for the given configuration. CTF content is loaded when a
// content directory is configured; load failures disable CTF mode.
func New(cfg Config) *App {
	a := &App{cfg: cfg}
	switch {
	case cfg.CTFContentDir != "":
		if bank, err := loadCTFBank(cfg.CTFContentDir); err != nil {
			a.ctfErr = err
		} else {
			a.ctf = bank
		}
	case cfg.CTFContentErr != "":
		a.ctfErr = errors.New(cfg.CTFContentErr)
	default:
		a.ctfErr = fmt.Errorf("CTF content not loaded: check CTF_CONTENT_DIR")
	}
	return a
}

// Config returns the resolved configuration.
func (a *App) Config() Config { return a.cfg }

// CTFError reports why CTF mode is disabled, if it is.
func (a *App) CTFError() error { return a.ctfErr }

// CTFSummary returns the loaded question count and maximum score.
func (a *App) CTFSummary() (questions, maxScore int, ok bool) {
	if a.ctf == nil {
		return 0, 0, false
	}
	return len(a.ctf.order), a.ctf.maxScore, true
}

// resolvePortfolioConfig picks up the public storage repo and source assets.
// PORTFOLIO_DIR defaults to a sibling folder named writeups.
func resolvePortfolioConfig(cfg *Config) {
	base := detectCodeRepoRoot()
	if base == "" {
		if wd, err := os.Getwd(); err == nil {
			base = wd
		}
	}
	parent := filepath.Dir(base)

	if strings.EqualFold(strings.TrimSpace(os.Getenv("PORTFOLIO_AUTO_SYNC")), "0") ||
		strings.EqualFold(strings.TrimSpace(os.Getenv("PORTFOLIO_AUTO_SYNC")), "false") {
		return
	}

	dir := expandHome(strings.TrimSpace(os.Getenv("PORTFOLIO_DIR")))
	if dir == "" && base != "" {
		dir = filepath.Join(parent, "writeups")
	}
	if dir != "" {
		if abs, err := filepath.Abs(dir); err == nil {
			cfg.PortfolioDir = abs
			if root, err := detectRepoRoot(abs); err == nil {
				cfg.PortfolioDir = root
			}
		}
	}

	if v := expandHome(strings.TrimSpace(os.Getenv("PORTFOLIO_TEMPLATES"))); v != "" {
		cfg.PortfolioTemplateDir = v
	} else if base != "" {
		cfg.PortfolioTemplateDir = filepath.Join(base, "docs", "templates", "portfolio")
	}

	if v := expandHome(strings.TrimSpace(os.Getenv("TUTORIAL_DATA"))); v != "" {
		cfg.TutorialDataSrc = v
	} else if v := expandHome(strings.TrimSpace(os.Getenv("SPLUNK_DOCKER_LAB_DIR"))); v != "" {
		cfg.TutorialDataSrc = filepath.Join(v, "tutorialdata.zip")
	} else if base != "" {
		cfg.TutorialDataSrc = filepath.Join(parent, "splunk-docker-lab", "tutorialdata.zip")
	}

	if v := expandHome(strings.TrimSpace(os.Getenv("CTF_QUESTIONS_CSV"))); v != "" {
		cfg.CTFQuestionsSrc = v
	} else if cfg.CTFContentDir != "" {
		cfg.CTFQuestionsSrc = filepath.Join(cfg.CTFContentDir, "ctf_questions.csv")
	}

	if cfg.PortfolioDir != "" {
		if _, err := os.Stat(cfg.PortfolioDir); err == nil {
			log.Printf("Portfolio auto-sync: %s", cfg.PortfolioDir)
		} else {
			log.Printf("Portfolio auto-sync: %s (will be created)", cfg.PortfolioDir)
		}
	}
}

func expandHome(p string) string {
	if !strings.HasPrefix(p, "~") {
		return p
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return p
	}
	return filepath.Join(home, strings.TrimPrefix(p, "~"))
}

func resolveTicketsDir() (string, error) {
	v := strings.TrimSpace(os.Getenv("TICKETS_DIR"))
	if v == "" {
		v = "tickets"
	}
	if strings.HasPrefix(v, "~") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("resolve TICKETS_DIR: %w", err)
		}
		v = filepath.Join(home, strings.TrimPrefix(v, "~"))
	}
	abs, err := filepath.Abs(v)
	if err != nil {
		return "", fmt.Errorf("resolve TICKETS_DIR: %w", err)
	}
	return filepath.Clean(abs), nil
}

func detectRepoRoot(dir string) (string, error) {
	cmd := exec.Command("git", "-C", dir, "rev-parse", "--show-toplevel")
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return filepath.Clean(strings.TrimSpace(string(out))), nil
}

func detectCodeRepoRoot() string {
	// The code repo is the repo containing main.go; when run from the ticketing
	// folder this resolves to the splunk-docker-lab repo root.
	root, err := detectRepoRoot(".")
	if err != nil {
		return ""
	}
	return root
}
