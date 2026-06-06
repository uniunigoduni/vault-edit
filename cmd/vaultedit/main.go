package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"vaultedit/internal/config"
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

	program := tea.NewProgram(tui.New(app), tea.WithAltScreen())
	if _, err := program.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "vault-editを終了しました: %v\n", err)
		os.Exit(1)
	}
}
