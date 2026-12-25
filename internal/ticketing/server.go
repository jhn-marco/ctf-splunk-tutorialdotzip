package ticketing

import (
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"splunk-ticketing/web"
)

var (
	ticketsDir     string // absolute path to tickets root (may be a subfolder of a git repo)
	ticketsRepo    string // absolute path to git repo root containing ticketsDir; empty disables auto-commit
	ticketsRepoErr string
	gitMu          sync.Mutex
	ctfContent     *ctfBank // read-only BOTSv3 CTF questions/answers/hints loaded at startup
)

var levelNames = map[string]string{"1": "spl fundamentals", "2": "data analysis", "3": "intermediate spl", "4": "advanced spl", "5": "production simulations"}

// Run starts the local ticketing server. Configuration comes from TICKETS_DIR,
// CTF_CONTENT_DIR, HOST, and PORT environment variables.
func Run() error {
	var err error
	ticketsDir, err = resolveTicketsDir()
	if err != nil {
		return err
	}
	info, err := os.Stat(ticketsDir)
	if err != nil {
		return fmt.Errorf("tickets dir %s not found (create it first): %w", ticketsDir, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("tickets path %s is not a directory", ticketsDir)
	}

	ticketsRepo, err = detectRepoRoot(ticketsDir)
	if err != nil {
		ticketsRepo = ""
		ticketsRepoErr = err.Error()
		log.Printf("WARNING: auto-commit disabled for tickets dir %s: no git repo found (%v)", ticketsDir, err)
	} else {
		log.Printf("Tickets dir: %s", ticketsDir)
		log.Printf("Tickets git repo: %s", ticketsRepo)
	}

	resolvePortfolioConfig()
	hydrated := true
	if err := hydrateTicketsFromPortfolio(); err != nil {
		hydrated = false
		log.Printf("WARNING: could not restore ticket data from portfolio: %v", err)
	} else {
		log.Printf("Ticket data hydrated from portfolio: %s", portfolioDir)
	}
	if !hydrated {
		log.Printf("WARNING: portfolio auto-sync skipped to avoid removing data in %s", portfolioDir)
	} else if warn := syncPortfolioLocked("sync portfolio"); warn != "" {
		log.Printf("WARNING: portfolio auto-sync: %s", warn)
	} else if portfolioDir != "" {
		log.Printf("Portfolio writeups ready: %s", portfolioDir)
	}

	if dir, err := resolveCTFContentDir(); err != nil {
		log.Printf("WARNING: CTF mode disabled: %v", err)
	} else if bank, err := loadCTFBank(dir); err != nil {
		log.Printf("WARNING: CTF mode disabled: %v", err)
	} else {
		ctfContent = bank
		log.Printf("CTF content: %s (%d questions, max %d pts)", dir, len(bank.order), bank.maxScore)
	}

	assetFS, err := fs.Sub(web.Assets, "assets")
	if err != nil {
		return fmt.Errorf("resolve embedded assets: %w", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/api/", api)
	mux.Handle("/assets/", http.StripPrefix("/assets/", http.FileServer(http.FS(assetFS))))
	mux.HandleFunc("/files/", func(w http.ResponseWriter, r *http.Request) {
		p := strings.Split(strings.TrimPrefix(r.URL.Path, "/files/"), "/")
		if len(p) != 4 || p[2] != "screenshots" || !imgRe.MatchString(p[3]) {
			http.NotFound(w, r)
			return
		}
		dir, ok := dirOf(p[0] + "/" + p[1])
		if !ok {
			http.NotFound(w, r)
			return
		}
		http.ServeFile(w, r, filepath.Join(dir, "screenshots", p[3]))
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(web.IndexHTML)
	})
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	host := strings.TrimSpace(os.Getenv("HOST"))
	if host == "" {
		host = "127.0.0.1"
	}
	addr := net.JoinHostPort(host, port)
	log.Printf("Ticketing running at http://%s (tickets: %s)", addr, ticketsDir)
	return http.ListenAndServe(addr, guard(mux))
}
