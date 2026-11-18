package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	tea "github.com/charmbracelet/bubbletea"
	"golang.org/x/term"

	"vaultedit/internal/config"
	"vaultedit/internal/diagnostics"
	"vaultedit/internal/drive"
	"vaultedit/internal/i18n"
	"vaultedit/internal/runtime"
	"vaultedit/internal/testmode"
	"vaultedit/internal/tui"
	"vaultedit/internal/web"
)

func main() {
	testMode, err := parseArgs(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}

	var paths config.Paths
	dataDirName := config.DataDirName
	if testMode {
		dataDirName = config.TestDataDirName
		paths, err = config.ResolveTestPaths()
	} else {
		paths, err = config.ResolvePaths()
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "起動に失敗しました: %v\n", err)
		os.Exit(1)
	}
	if err := paths.Ensure(); err != nil {
		fmt.Fprintf(os.Stderr, "%s を準備できません: %v\n", dataDirName, err)
		os.Exit(1)
	}

	if logger, logErr := diagnostics.NewLogger(paths.DataDir); logErr == nil {
		slog.SetDefault(logger)
		// Keep legacy log.Printf (which may include external error text) in
		// journald only. The downloadable JSONL contains metadata-only slog events.
		log.SetOutput(os.Stderr)
		slog.Info("server.started", "component", "diagnostics", "version", runtime.Version, "mode", map[bool]string{true: "test", false: "normal"}[testMode])
	} else {
		fmt.Fprintf(os.Stderr, "診断ログファイルを作れません（journald は継続利用可能）: %v\n", logErr)
	}
	app := runtime.New(paths)
	if testMode {
		fmt.Println("テスト動作確認モードで起動しています。ダミーのストレージフォルダとダミーAPIを使い、OAuth認証はスキップします。")
		localClient, err := testmode.Setup(paths)
		if err != nil {
			fmt.Fprintf(os.Stderr, "テスト動作確認モードの初期化に失敗しました: %v\n", err)
			os.Exit(1)
		}
		app.SetDriveFactory(func(ctx context.Context) (drive.Client, error) {
			return localClient, nil
		})
		app.SetAuthResetHook(func() error {
			return testmode.RewriteDummyToken(paths)
		})
	}

	app.StartDiaryTicker()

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

// parseArgs recognizes exactly one optional flag, --test, which starts テスト動作確認モード
// (test mode). Any other argument keeps the existing "no CLI options" behavior.
func parseArgs(args []string) (testMode bool, err error) {
	if len(args) == 0 {
		return false, nil
	}
	if len(args) == 1 && args[0] == "--test" {
		return true, nil
	}
	return false, fmt.Errorf("vault-edit で使えるコマンドラインオプションは --test だけです。")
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
