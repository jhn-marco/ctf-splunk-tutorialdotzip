package ticketing

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func gitCmd(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=test", "GIT_AUTHOR_EMAIL=test@example.com",
		"GIT_COMMITTER_NAME=test", "GIT_COMMITTER_EMAIL=test@example.com")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func TestPortfolioAutoSync(t *testing.T) {
	old := struct {
		ticketsDir, ticketsRepo, portfolioDir, templateDir, tutorialData, questionsCSV string
		ctfContent                                                                     *ctfBank
	}{ticketsDir, ticketsRepo, portfolioDir, portfolioTemplateDir, tutorialDataSrc, ctfQuestionsSrc, ctfContent}
	defer func() {
		ticketsDir, ticketsRepo, portfolioDir, portfolioTemplateDir = old.ticketsDir, old.ticketsRepo, old.portfolioDir, old.templateDir
		tutorialDataSrc, ctfQuestionsSrc, ctfContent = old.tutorialData, old.questionsCSV, old.ctfContent
	}()

	root := t.TempDir()
	tickets := filepath.Join(root, "tickets")
	q1 := filepath.Join(tickets, "level-01", "a01-inventory")
	writeTestFile(t, filepath.Join(q1, "assignment.md"), "# A01 brief\n")
	writeTestFile(t, filepath.Join(q1, "report.md"), "# PART 2: INVESTIGATION REPORT\n\n## 5. Findings\nFound things.\n")
	writeTestFile(t, filepath.Join(q1, "A01.spl"), "index=tutorial earliest=0\n")
	writeTestFile(t, filepath.Join(q1, "screenshots", "01.png"), "png")
	writeTestFile(t, filepath.Join(q1, ".status"), `{"status":"closed","submitted":"2026-12-26"}`)
	writeTestFile(t, filepath.Join(q1, "scratch.txt"), "private")

	q1Open := filepath.Join(tickets, "level-01", "a02-open")
	writeTestFile(t, filepath.Join(q1Open, "assignment.md"), "| Assignment ID | `A02` |\n| Assignment Title | Open Assignment |\n| Level | `1 - SPL Fundamentals` |\n")
	writeTestFile(t, filepath.Join(q1Open, "report.md"), "# PART 2: INVESTIGATION REPORT\n\n## 5. Findings\nNot done.\n")
	writeTestFile(t, filepath.Join(q1Open, "A02.spl"), "index=tutorial\n")
	writeTestFile(t, filepath.Join(q1Open, "screenshots", "01.png"), "png")
	writeTestFile(t, filepath.Join(q1Open, ".status"), `{"status":"open"}`)

	q200 := filepath.Join(tickets, "ctf", "q200")
	writeTestFile(t, filepath.Join(q200, "report.md"), "# PART 2: INVESTIGATION REPORT\n\n## 5. Findings\nAWS users.\n")
	writeTestFile(t, filepath.Join(q200, "query.spl"), "index=botsv3\n")
	writeTestFile(t, filepath.Join(q200, "screenshots", "01.png"), "png")
	writeTestFile(t, filepath.Join(q200, ".ctf"), `{"number":"200","hintsUsed":1,"solvedAt":"2026-12-26","points":105}`)
	writeTestFile(t, filepath.Join(q200, ".status"), `{"status":"open"}`)

	q201 := filepath.Join(tickets, "ctf", "q201")
	writeTestFile(t, filepath.Join(q201, "report.md"), "# PART 2: INVESTIGATION REPORT\n\n## 5. Findings\nStill open.\n")
	writeTestFile(t, filepath.Join(q201, "query.spl"), "index=botsv3\n")
	writeTestFile(t, filepath.Join(q201, ".ctf"), `{"number":"201","hintsUsed":2}`)
	writeTestFile(t, filepath.Join(q201, ".status"), `{"status":"open"}`)

	dataSrc := filepath.Join(root, "tutorialdata.zip")
	writeTestFile(t, dataSrc, "zipdata")
	questionsSrc := filepath.Join(root, "ctf_questions.csv")
	writeTestFile(t, questionsSrc, "_key,Number,Question\n,200,Which users?\n,201,What bucket?\n")

	// Local portfolio clone with a bare remote so push is exercised offline.
	portfolio := filepath.Join(root, "writeups")
	remote := filepath.Join(root, "remote.git")
	if err := os.MkdirAll(portfolio, 0o755); err != nil {
		t.Fatal(err)
	}
	gitCmd(t, root, "init", "--bare", "-b", "main", remote)
	gitCmd(t, portfolio, "init", "-b", "main")
	gitCmd(t, portfolio, "remote", "add", "origin", remote)
	writeTestFile(t, filepath.Join(portfolio, "README.md"), "initial\n")
	gitCmd(t, portfolio, "add", "README.md")
	gitCmd(t, portfolio, "commit", "-m", "init")

	ticketsDir, ticketsRepo = tickets, ""
	portfolioDir = portfolio
	portfolioTemplateDir = repoPath("docs", "templates", "portfolio")
	tutorialDataSrc, ctfQuestionsSrc = dataSrc, questionsSrc
	ctfContent = testCTFBank(t)

	if warn := syncPortfolioLocked("A01: imported"); warn != "" {
		t.Fatalf("syncPortfolioLocked: %s", warn)
	}

	wantFiles := []string{
		"index.html", "README.md",
		"splunktutorial/tutorial-write-up.md",
		"splunktutorial/assignments/level-01/a01-inventory/assignment.md",
		"splunktutorial/assignments/level-01/a01-inventory/report.md",
		"splunktutorial/assignments/level-01/a01-inventory/A01.spl",
		"splunktutorial/assignments/level-01/a01-inventory/.status",
		"splunktutorial/assignments/level-01/a01-inventory/screenshots/01.png",
		"splunktutorial/tutorialdata.zip",
		"splunkbotsv3/botsv3-write-up.md",
		"splunkbotsv3/ctf/q200/report.md",
		"splunkbotsv3/ctf/q200/query.spl",
		"splunkbotsv3/ctf/q200/.ctf",
		"splunkbotsv3/ctf/q200/.status",
		"splunkbotsv3/ctf/q200/screenshots/01.png",
		"splunkbotsv3/questions.csv",
	}
	for _, rel := range wantFiles {
		if _, err := os.Stat(filepath.Join(portfolio, filepath.FromSlash(rel))); err != nil {
			t.Errorf("missing %s: %v", rel, err)
		}
	}
	for _, rel := range []string{
		"splunktutorial/assignments/level-01/a01-inventory/scratch.txt",
		"splunktutorial/assignments/level-01/a02-open/assignment.md",
		"splunktutorial/assignments/level-01/a02-open/report.md",
		"splunkbotsv3/ctf/q201/report.md",
		"splunkbotsv3/ctf/q201/query.spl",
		"splunkbotsv3/ctf/q201/.ctf",
		"splunkbotsv3/ctf/q201/.status",
	} {
		if _, err := os.Stat(filepath.Join(portfolio, filepath.FromSlash(rel))); !os.IsNotExist(err) {
			t.Errorf("unexpected unpublished file %s", rel)
		}
	}
	assignDoc, err := os.ReadFile(filepath.Join(portfolio, "splunktutorial", "tutorial-write-up.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(assignDoc), "](assignments/level-01/a01-inventory/report.md)") {
		t.Error("assignment write-up missing portfolio link")
	}
	if strings.Contains(string(assignDoc), "](../tickets/") {
		t.Error("assignment write-up still has ../tickets/ links")
	}
	if strings.Contains(string(assignDoc), "Open Assignment") || strings.Contains(string(assignDoc), "a02-open") || strings.Contains(string(assignDoc), "A02") {
		t.Error("assignment write-up contains open assignment")
	}
	ctfDoc, err := os.ReadFile(filepath.Join(portfolio, "splunkbotsv3", "botsv3-write-up.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(ctfDoc), "[tutorial-write-up.md](../splunktutorial/tutorial-write-up.md)") {
		t.Error("CTF write-up missing portfolio cross-link")
	}
	if strings.Contains(string(ctfDoc), "Q201") {
		t.Error("CTF write-up contains unsolved question")
	}

	// Verify the push reached the remote.
	logOut, err := exec.Command("git", "-C", remote, "log", "--oneline", "main").CombinedOutput()
	if err != nil || !strings.Contains(string(logOut), "A01: imported") {
		t.Fatalf("remote log = %q, err = %v", logOut, err)
	}

	// Deleting a screenshot in tickets removes it from the portfolio too.
	if err := os.Remove(filepath.Join(q1, "screenshots", "01.png")); err != nil {
		t.Fatal(err)
	}
	if warn := syncPortfolioLocked("A01: remove screenshot"); warn != "" {
		t.Fatalf("second sync: %s", warn)
	}
	if _, err := os.Stat(filepath.Join(portfolio, "splunktutorial", "assignments", "level-01", "a01-inventory", "screenshots", "01.png")); !os.IsNotExist(err) {
		t.Error("deleted screenshot was not removed from portfolio")
	}
}

func TestGitCommitTicketPushesBothRepos(t *testing.T) {
	old := struct {
		ticketsDir, ticketsRepo, portfolioDir, templateDir, tutorialData, questionsCSV string
		ctfContent                                                                     *ctfBank
	}{ticketsDir, ticketsRepo, portfolioDir, portfolioTemplateDir, tutorialDataSrc, ctfQuestionsSrc, ctfContent}
	defer func() {
		ticketsDir, ticketsRepo, portfolioDir, portfolioTemplateDir = old.ticketsDir, old.ticketsRepo, old.portfolioDir, old.templateDir
		tutorialDataSrc, ctfQuestionsSrc, ctfContent = old.tutorialData, old.questionsCSV, old.ctfContent
	}()

	root := t.TempDir()
	working := filepath.Join(root, "workspace")
	portfolio := filepath.Join(root, "writeups")
	workingRemote := filepath.Join(root, "working-remote.git")
	portfolioRemote := filepath.Join(root, "portfolio-remote.git")
	for _, repo := range []struct{ dir, remote string }{{working, workingRemote}, {portfolio, portfolioRemote}} {
		if err := os.MkdirAll(repo.dir, 0o755); err != nil {
			t.Fatal(err)
		}
		gitCmd(t, root, "init", "--bare", "-b", "main", repo.remote)
		gitCmd(t, repo.dir, "init", "-b", "main")
		gitCmd(t, repo.dir, "remote", "add", "origin", repo.remote)
		writeTestFile(t, filepath.Join(repo.dir, "README.md"), "init\n")
		gitCmd(t, repo.dir, "add", "README.md")
		gitCmd(t, repo.dir, "commit", "-m", "init")
	}

	ticket := filepath.Join(working, "tickets", "level-01", "a01-inventory")
	writeTestFile(t, filepath.Join(ticket, "report.md"), "# PART 2: INVESTIGATION REPORT\n\n## 5. Findings\nDone.\n")
	writeTestFile(t, filepath.Join(ticket, "A01.spl"), "index=tutorial\n")
	writeTestFile(t, filepath.Join(ticket, ".status"), `{"status":"closed","submitted":"2026-12-26"}`)
	writeTestFile(t, filepath.Join(root, "tutorialdata.zip"), "zip")
	writeTestFile(t, filepath.Join(root, "ctf_questions.csv"), "_key,Number,Question\n,1,Prompt\n")

	ticketsDir = filepath.Join(working, "tickets")
	ticketsRepo = working
	portfolioDir = portfolio
	portfolioTemplateDir = repoPath("docs", "templates", "portfolio")
	tutorialDataSrc = filepath.Join(root, "tutorialdata.zip")
	ctfQuestionsSrc = filepath.Join(root, "ctf_questions.csv")
	ctfContent = testCTFBank(t)

	if warn := gitCommitTicket(ticket, "A01: submitted"); warn != "" {
		t.Fatalf("gitCommitTicket: %s", warn)
	}
	for _, tc := range []struct{ remote, dir, want string }{
		{workingRemote, working, "tickets/level-01/a01-inventory/report.md"},
		{portfolioRemote, portfolio, "splunktutorial/assignments/level-01/a01-inventory/report.md"},
	} {
		logOut, err := exec.Command("git", "-C", tc.remote, "log", "--oneline", "main").CombinedOutput()
		if err != nil || !strings.Contains(string(logOut), "A01: submitted") {
			t.Errorf("remote %s log = %q, err = %v", tc.remote, logOut, err)
		}
		if _, err := os.Stat(filepath.Join(tc.dir, filepath.FromSlash(tc.want))); err != nil {
			t.Errorf("missing %s in %s: %v", tc.want, tc.dir, err)
		}
	}
}

func TestPortfolioAutoCreatesFolder(t *testing.T) {
	old := struct {
		ticketsDir, ticketsRepo, portfolioDir, templateDir, tutorialData, questionsCSV string
		ctfContent                                                                     *ctfBank
	}{ticketsDir, ticketsRepo, portfolioDir, portfolioTemplateDir, tutorialDataSrc, ctfQuestionsSrc, ctfContent}
	defer func() {
		ticketsDir, ticketsRepo, portfolioDir, portfolioTemplateDir = old.ticketsDir, old.ticketsRepo, old.portfolioDir, old.templateDir
		tutorialDataSrc, ctfQuestionsSrc, ctfContent = old.tutorialData, old.questionsCSV, old.ctfContent
	}()

	root := t.TempDir()
	tickets := filepath.Join(root, "tickets")
	ticket := filepath.Join(tickets, "level-01", "a01-inventory")
	writeTestFile(t, filepath.Join(ticket, "assignment.md"), "# brief\n")
	writeTestFile(t, filepath.Join(ticket, "report.md"), "# PART 2: INVESTIGATION REPORT\n\n## 5. Findings\nDone.\n")
	writeTestFile(t, filepath.Join(ticket, "A01.spl"), "index=tutorial\n")
	writeTestFile(t, filepath.Join(ticket, "screenshots", "01.png"), "png")
	writeTestFile(t, filepath.Join(ticket, ".status"), `{"status":"closed"}`)

	portfolio := filepath.Join(root, "new-writeups")
	ticketsDir, ticketsRepo = tickets, ""
	portfolioDir = portfolio
	portfolioTemplateDir = repoPath("docs", "templates", "portfolio")
	// A missing tutorial dataset is optional and must not produce a warning.
	tutorialDataSrc, ctfQuestionsSrc = filepath.Join(root, "missing-tutorialdata.zip"), ""
	ctfContent = testCTFBank(t)

	if warn := syncPortfolioLocked("first run"); warn != "" {
		t.Fatalf("syncPortfolioLocked: %s", warn)
	}
	for _, rel := range []string{
		"index.html",
		"splunktutorial/tutorial-write-up.md",
		"splunktutorial/assignments/level-01/a01-inventory/report.md",
		"splunktutorial/assignments/level-01/a01-inventory/.status",
		"splunktutorial/assignments/level-01/a01-inventory/screenshots/01.png",
		"splunkbotsv3/botsv3-write-up.md",
	} {
		if _, err := os.Stat(filepath.Join(portfolio, filepath.FromSlash(rel))); err != nil {
			t.Errorf("missing generated file %s: %v", rel, err)
		}
	}
}

func TestHydrateTicketsFromPortfolio(t *testing.T) {
	oldTickets, oldPortfolio := ticketsDir, portfolioDir
	defer func() { ticketsDir, portfolioDir = oldTickets, oldPortfolio }()

	root := t.TempDir()
	tickets := filepath.Join(root, "tickets")
	portfolio := filepath.Join(root, "writeups")
	writeTestFile(t, filepath.Join(portfolio, "splunktutorial", "assignments", "level-01", "a01-inventory", "assignment.md"), "# brief\n")
	writeTestFile(t, filepath.Join(portfolio, "splunktutorial", "assignments", "level-01", "a01-inventory", "report.md"), "# report\n")
	writeTestFile(t, filepath.Join(portfolio, "splunktutorial", "assignments", "level-01", "a01-inventory", "A01.spl"), "index=tutorial\n")
	writeTestFile(t, filepath.Join(portfolio, "splunktutorial", "assignments", "level-01", "a01-inventory", ".status"), `{"status":"closed"}`)
	writeTestFile(t, filepath.Join(portfolio, "splunktutorial", "assignments", "level-01", "a01-inventory", "screenshots", "01.png"), "png")
	writeTestFile(t, filepath.Join(portfolio, "splunkbotsv3", "ctf", "q200", "report.md"), "# ctf report\n")
	writeTestFile(t, filepath.Join(portfolio, "splunkbotsv3", "ctf", "q200", ".ctf"), `{"number":"200","hintsUsed":1}`)
	writeTestFile(t, filepath.Join(portfolio, "splunkbotsv3", "ctf", "q200", ".status"), `{"status":"open"}`)

	ticketsDir, portfolioDir = tickets, portfolio
	if err := hydrateTicketsFromPortfolio(); err != nil {
		t.Fatalf("hydrateTicketsFromPortfolio: %v", err)
	}
	for _, rel := range []string{
		"level-01/a01-inventory/assignment.md",
		"level-01/a01-inventory/report.md",
		"level-01/a01-inventory/A01.spl",
		"level-01/a01-inventory/.status",
		"level-01/a01-inventory/screenshots/01.png",
		"ctf/q200/report.md",
		"ctf/q200/.ctf",
		"ctf/q200/.status",
	} {
		if _, err := os.Stat(filepath.Join(tickets, filepath.FromSlash(rel))); err != nil {
			t.Errorf("missing hydrated file %s: %v", rel, err)
		}
	}
}

func TestCopyQuestionsCSVRRefusesSensitiveColumns(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "in.csv")
	dst := filepath.Join(dir, "out.csv")
	writeTestFile(t, src, "Number,Question,Answer\n200,Who?,bob\n")
	if err := copyQuestionsCSV(src, dst); err == nil || !strings.Contains(err.Error(), "sensitive column") {
		t.Fatalf("expected refusal for Answer column, got %v", err)
	}
	if _, err := os.Stat(dst); !os.IsNotExist(err) {
		t.Fatal("sensitive CSV was written")
	}
}

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
