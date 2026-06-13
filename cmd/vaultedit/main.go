package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	tea "github.com/charmbracelet/bubbletea"
	"golang.org/x/term"

	"vaultedit/internal/config"
	"vaultedit/internal/i18n"
	"vaultedit/internal/runtime"
	"vaultedit/internal/tui"
	"vaultedit/internal/web"
)

func main() {
	if len(os.Args) > 1 {
		fmt.Fprintln(os.Stderr, "vault-edit はコマンドラインオプションに対応していません。")
		os.Exit(2)
	}

	paths, err := config.ResolvePaths()
	if err != nil {
		fmt.Fprintf(os.Stderr, "起動に失敗しました: %v\n", err)
		os.Exit(1)
	}
	if err := paths.Ensure(); err != nil {
		fmt.Fprintf(os.Stderr, "vault-edit_data を準備できません: %v\n", err)
		os.Exit(1)
	}

	app := runtime.New(paths)
	webServer, err := web.Start(app)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Web UIを起動できません: %v\n", err)
		os.Exit(1)
	}
	defer webServer.Close()

	if !hasInteractiveTerminal() {
		runHeadless(app)
		return
	}

	program := tea.NewProgram(tui.New(app), tea.WithAltScreen())
	if _, err := program.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "vault-editを終了しました: %v\n", err)
		os.Exit(1)
	}
}

func hasInteractiveTerminal() bool {
	return term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stdout.Fd()))
}

func runHeadless(app *runtime.App) {
	language, _ := app.Language()
	if i18n.IsEnglish(language) {
		fmt.Println("No TTY detected. Starting Web UI only.")
	} else {
		fmt.Println("TTYがないためWeb UIのみで起動しています。")
	}
	lanURLs := app.WebLANURLs()
	if len(lanURLs) == 0 {
		if i18n.IsEnglish(language) {
			fmt.Println("No LAN Web UI URL was detected.")
		} else {
			fmt.Println("LAN用Web UI URLを検出できませんでした。")
		}
	} else {
		for _, url := range lanURLs {
			fmt.Println("Web UI:", url)
		}
	}
	if i18n.IsEnglish(language) {
		fmt.Println("Web login password:", app.Paths.WebPasswordFile)
	} else {
		fmt.Println("Webログインパスワード:", app.Paths.WebPasswordFile)
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop
}
