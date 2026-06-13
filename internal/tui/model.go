package tui

import (
	"context"
	"errors"
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"vaultedit/internal/auth"
	"vaultedit/internal/core"
	"vaultedit/internal/drive"
	"vaultedit/internal/runtime"
	"vaultedit/internal/setup"
)

type screen int

const (
	screenBoot screen = iota
	screenSetup
	screenAuth
	screenVault
	screenExplorer
	screenInputName
	screenEditor
	screenDiscardConfirm
	screenReset
	screenResetConfirm
	screenLoading
)

type pathItem struct {
	ID   string
	Name string
}

type inputKind int

const (
	inputMarkdown inputKind = iota
	inputFolder
)

type resetKind int

const (
	resetOAuth resetKind = iota
	resetVault
)

type model struct {
	app *runtime.App

	screen screen
	width  int
	height int

	status string
	err    string

	authURL  string
	authPort int

	vaultPath []pathItem
	folders   []core.FileMeta

	explorerPath []pathItem
	entries      []core.ExplorerEntry
	selected     int

	inputName string
	inputErr  string
	inputKind inputKind
	editor    editorState

	resetChoice resetKind
}

type setupMsg struct{}
type needAuthMsg struct{}
type authStartedMsg struct {
	url     string
	port    int
	session *auth.Session
	err     error
}
type authDoneMsg struct{ err error }
type foldersLoadedMsg struct {
	path    []pathItem
	folders []core.FileMeta
	err     error
}
type explorerLoadedMsg struct {
	path    []pathItem
	entries []core.ExplorerEntry
	err     error
}
type fileLoadedMsg struct {
	name     string
	parentID string
	content  string
	snapshot *core.FileSnapshot
	err      error
}
type savedMsg struct {
	result drive.SaveResult
	wasNew bool
	err    error
}
type folderCreatedMsg struct {
	result drive.CreateFolderResult
	err    error
}
type resetMsg struct {
	kind resetKind
	err  error
}

func New(app *runtime.App) tea.Model {
	return model{
		app:    app,
		screen: screenBoot,
	}
}

func (m model) Init() tea.Cmd {
	return tea.Batch(tea.DisableMouse, tea.EnableBracketedPaste, initializeCmd(m.app))
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil
	case setupMsg:
		m.screen = screenSetup
		m.err = ""
		return m, nil
	case needAuthMsg:
		m.screen = screenAuth
		m.status = "OAuth認証を開始しています"
		return m, startAuthCmd(m.app)
	case authStartedMsg:
		if msg.err != nil {
			if errors.Is(msg.err, auth.ErrMissingOAuthClient) {
				m.screen = screenSetup
			}
			m.err = msg.err.Error()
			return m, nil
		}
		m.screen = screenAuth
		m.authURL = msg.url
		m.authPort = msg.port
		m.status = "ブラウザで認証してください"
		return m, waitAuthCmd(msg.session)
	case authDoneMsg:
		if msg.err != nil {
			m.err = msg.err.Error()
			return m, nil
		}
		m.status = "認証が完了しました"
		m.err = ""
		return m, loadVaultFoldersCmd(m.app, []pathItem{{ID: "root", Name: "マイドライブ"}})
	case foldersLoadedMsg:
		if msg.err != nil {
			if next, cmd, ok := m.handleReauthRequired(msg.err); ok {
				return next, cmd
			}
			m.err = msg.err.Error()
			return m, nil
		}
		m.screen = screenVault
		m.vaultPath = msg.path
		m.folders = msg.folders
		m.selected = 0
		m.err = ""
		return m, nil
	case explorerLoadedMsg:
		if msg.err != nil {
			if next, cmd, ok := m.handleReauthRequired(msg.err); ok {
				return next, cmd
			}
			m.err = msg.err.Error()
			return m, nil
		}
		m.screen = screenExplorer
		m.explorerPath = msg.path
		m.entries = msg.entries
		if m.selected >= len(m.entries) {
			m.selected = len(m.entries) - 1
		}
		if m.selected < 0 {
			m.selected = 0
		}
		m.err = ""
		return m, nil
	case fileLoadedMsg:
		if msg.err != nil {
			if next, cmd, ok := m.handleReauthRequired(msg.err); ok {
				return next, cmd
			}
			m.err = msg.err.Error()
			m.screen = screenExplorer
			return m, nil
		}
		m.editor = newEditor(msg.parentID, msg.name, msg.content, msg.snapshot)
		m.screen = screenEditor
		m.status = editingStatus(msg.name, false)
		m.err = ""
		return m, nil
	case savedMsg:
		if msg.err != nil {
			if next, cmd, ok := m.handleReauthRequired(msg.err); ok {
				return next, cmd
			}
			m.err = msg.err.Error()
			m.screen = screenEditor
			return m, nil
		}
		m.status = savedStatus(msg)
		return m, loadExplorerCmd(m.app, m.explorerPath)
	case folderCreatedMsg:
		if msg.err != nil {
			if next, cmd, ok := m.handleReauthRequired(msg.err); ok {
				return next, cmd
			}
			m.err = msg.err.Error()
			m.screen = screenExplorer
			return m, nil
		}
		m.status = "フォルダを作成しました: " + msg.result.Name
		return m, loadExplorerCmd(m.app, m.explorerPath)
	case resetMsg:
		if msg.err != nil {
			m.err = msg.err.Error()
			return m, nil
		}
		m.status = "OAuth認証とvault設定をリセットしました"
		m.err = ""
		return m, initializeCmd(m.app)
	}

	switch msg := msg.(type) {
	case tea.MouseMsg:
		return m, nil
	case tea.KeyMsg:
		key := msg
		if key.Paste && m.screen != screenEditor && m.screen != screenInputName {
			return m, nil
		}
		if key.Type == tea.KeyCtrlC {
			return m, tea.Quit
		}
		switch m.screen {
		case screenSetup:
			return m.updateSetup(key)
		case screenAuth:
			return m.updateAuth(key)
		case screenVault:
			return m.updateVault(key)
		case screenExplorer:
			return m.updateExplorer(key)
		case screenInputName:
			return m.updateInputName(key)
		case screenEditor:
			return m.updateEditor(key)
		case screenDiscardConfirm:
			return m.updateDiscardConfirm(key)
		case screenReset:
			return m.updateReset(key)
		case screenResetConfirm:
			return m.updateResetConfirm(key)
		}
	}
	return m, nil
}

func (m model) View() string {
	if m.width == 0 {
		return ""
	}
	switch m.screen {
	case screenSetup:
		return m.frame(m.viewSetup())
	case screenAuth:
		return m.frame(m.viewAuth())
	case screenVault:
		return m.frame(m.viewVault())
	case screenExplorer:
		return m.frame(m.viewExplorer())
	case screenInputName:
		return m.frame(m.viewInputName())
	case screenEditor:
		return m.frame(m.viewEditor())
	case screenDiscardConfirm:
		return m.frame(m.viewDiscardConfirm())
	case screenReset:
		return m.frame(m.viewReset())
	case screenResetConfirm:
		return m.frame(m.viewResetConfirm())
	default:
		return m.frame("読み込み中...")
	}
}

func (m model) handleReauthRequired(err error) (tea.Model, tea.Cmd, bool) {
	if !errors.Is(err, auth.ErrOAuthReauthRequired) {
		return m, nil, false
	}
	m.screen = screenAuth
	m.authURL = ""
	m.authPort = 0
	m.err = err.Error()
	m.status = "OAuth認証をやり直してください"
	return m, startAuthCmd(m.app), true
}

func (m model) updateSetup(key tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch key.String() {
	case "enter", "r":
		return m, initializeCmd(m.app)
	}
	return m, nil
}

func (m model) updateAuth(key tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch key.String() {
	case "enter", "r":
		if m.authURL != "" {
			return m, nil
		}
		return m, startAuthCmd(m.app)
	}
	return m, nil
}

func (m model) updateVault(key tea.KeyMsg) (tea.Model, tea.Cmd) {
	count := len(m.folders) + 1
	if len(m.vaultPath) > 1 {
		count++
	}
	switch key.String() {
	case "up":
		if m.selected > 0 {
			m.selected--
		}
	case "down":
		if m.selected < count-1 {
			m.selected++
		}
	case "enter":
		index := m.selected
		if index == 0 {
			current := m.vaultPath[len(m.vaultPath)-1]
			if err := m.app.SaveVaultRoot(current.ID, current.Name); err != nil {
				m.err = err.Error()
				return m, nil
			}
			m.explorerPath = []pathItem{current}
			return m, loadExplorerCmd(m.app, m.explorerPath)
		}
		if len(m.vaultPath) > 1 {
			if index == 1 {
				nextPath := append([]pathItem(nil), m.vaultPath[:len(m.vaultPath)-1]...)
				return m, loadVaultFoldersCmd(m.app, nextPath)
			}
			index--
		}
		folderIndex := index - 1
		if folderIndex >= 0 && folderIndex < len(m.folders) {
			folder := m.folders[folderIndex]
			nextPath := append(append([]pathItem(nil), m.vaultPath...), pathItem{ID: folder.ID, Name: folder.Name})
			return m, loadVaultFoldersCmd(m.app, nextPath)
		}
	case "r":
		m.screen = screenReset
		m.resetChoice = resetOAuth
	}
	return m, nil
}

func (m model) updateExplorer(key tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch key.String() {
	case "up":
		if m.selected > 0 {
			m.selected--
		} else if len(m.explorerPath) == 1 {
			m.selected = -1
		}
	case "down":
		if m.selected < 0 {
			m.selected = 0
		} else if m.selected < len(m.entries)-1 {
			m.selected++
		}
	case "right":
		if index := core.NewMDIndex(m.entries); index >= 0 {
			m.selected = index
		}
	case "r":
		m.screen = screenReset
		m.resetChoice = resetOAuth
	case "enter":
		if m.selected < 0 {
			m.screen = screenReset
			m.resetChoice = resetOAuth
			return m, nil
		}
		if len(m.entries) == 0 {
			return m, nil
		}
		entry := m.entries[m.selected]
		switch entry.Kind {
		case core.EntryParent:
			if len(m.explorerPath) > 1 {
				nextPath := append([]pathItem(nil), m.explorerPath[:len(m.explorerPath)-1]...)
				return m, loadExplorerCmd(m.app, nextPath)
			}
		case core.EntryFolder:
			nextPath := append(append([]pathItem(nil), m.explorerPath...), pathItem{ID: entry.File.ID, Name: entry.File.Name})
			return m, loadExplorerCmd(m.app, nextPath)
		case core.EntryNewFolder:
			m.screen = screenInputName
			m.inputKind = inputFolder
			m.inputName = ""
			m.inputErr = ""
		case core.EntryNewMD:
			m.screen = screenInputName
			m.inputKind = inputMarkdown
			m.inputName = ""
			m.inputErr = ""
		case core.EntryMD:
			parent := m.explorerPath[len(m.explorerPath)-1].ID
			m.status = entry.File.Name + "を読み込んでいます"
			return m, loadFileCmd(m.app, parent, entry.File)
		}
	}
	return m, nil
}

func (m model) updateInputName(key tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch key.String() {
	case "esc":
		m.screen = screenExplorer
	case "enter":
		parent := m.explorerPath[len(m.explorerPath)-1].ID
		if m.inputKind == inputFolder {
			if !core.ValidFolderName(m.inputName) {
				m.inputErr = "フォルダ名を入力してください。パス区切り文字は使えません。"
				return m, nil
			}
			m.screen = screenLoading
			return m, createFolderCmd(m.app, parent, strings.TrimSpace(m.inputName))
		}
		if !core.ValidMarkdownBaseName(m.inputName) {
			m.inputErr = "ファイル名を入力してください。パス区切り文字は使えません。"
			return m, nil
		}
		name := core.NormalizeMarkdownName(m.inputName)
		m.editor = newEditor(parent, name, "", nil)
		m.screen = screenEditor
		m.status = editingStatus(name, true)
		m.err = ""
	case "backspace":
		if m.inputName != "" {
			runes := []rune(m.inputName)
			m.inputName = string(runes[:len(runes)-1])
		}
	default:
		if key.Type == tea.KeyRunes {
			m.inputName += string(key.Runes)
		}
	}
	return m, nil
}

func (m model) updateEditor(key tea.KeyMsg) (tea.Model, tea.Cmd) {
	if key.Type == tea.KeyRunes && key.String() != "enter" {
		m.editor = m.editor.insert(string(key.Runes))
		return m, nil
	}
	updated, action := m.editor.update(key.String())
	m.editor = updated
	switch action {
	case editorSave:
		m.screen = screenLoading
		m.status = m.editor.name + "を保存しています"
		return m, saveEditorCmd(m.app, m.editor)
	case editorDiscard:
		m.screen = screenDiscardConfirm
	}
	return m, nil
}

func (m model) updateDiscardConfirm(key tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch key.String() {
	case "y", "Y", "enter":
		m.status = discardedStatus(m.editor)
		return m, loadExplorerCmd(m.app, m.explorerPath)
	case "n", "N", "esc":
		m.screen = screenEditor
		m.status = editingStatus(m.editor.name, m.editor.snapshot == nil)
	}
	return m, nil
}

func (m model) updateReset(key tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch key.String() {
	case "up", "down":
		if m.resetChoice == resetOAuth {
			m.resetChoice = resetVault
		} else {
			m.resetChoice = resetOAuth
		}
	case "enter":
		m.screen = screenResetConfirm
	case "esc", "n", "N":
		m.screen = screenExplorer
		if len(m.explorerPath) == 0 {
			m.screen = screenVault
		}
	}
	return m, nil
}

func (m model) updateResetConfirm(key tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch key.String() {
	case "y", "Y", "enter":
		return m, resetCmd(m.app, m.resetChoice)
	case "n", "N", "esc":
		m.screen = screenReset
	}
	return m, nil
}

func (m model) frame(body string) string {
	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("42"))
	if m.titleSelected() {
		titleStyle = titleStyle.Foreground(lipgloss.Color("0")).Background(lipgloss.Color("42")).Padding(0, 1)
	}
	title := titleStyle.Render("vault-edit " + runtime.Version)
	var out strings.Builder
	out.WriteString(title)
	out.WriteString("\n")
	lanURLs := m.app.WebLANURLs()
	if len(lanURLs) > 0 {
		out.WriteString("Web UI: ")
		out.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("39")).Render(lanURLs[0]))
		if len(lanURLs) > 1 {
			out.WriteString(" ほか")
			out.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("39")).Render(strconv.Itoa(len(lanURLs) - 1)))
			out.WriteString("件")
		}
		out.WriteString("\n")
	}
	out.WriteString("Webログインパスワード: ")
	out.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("220")).Render(m.app.Paths.WebPasswordFile))
	out.WriteString("\n")
	if m.status != "" {
		out.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("220")).Render(m.status))
		out.WriteString("\n")
	}
	if m.err != "" {
		out.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("203")).Render(m.err))
		out.WriteString("\n")
	}
	out.WriteString("\n")
	out.WriteString(body)
	return lipgloss.NewStyle().Padding(1, 2).Render(out.String())
}

func (m model) titleSelected() bool {
	return m.screen == screenExplorer && len(m.explorerPath) == 1 && m.selected < 0
}

func (m model) viewSetup() string {
	return setup.Plain(m.app.Paths.OAuthClientFile)
}

func (m model) viewAuth() string {
	if m.authURL == "" {
		return "OAuth認証を準備しています..."
	}
	return setup.CLIAuthHint(displayWebURL(m.app), m.app.Paths.AuthURLFile, m.authPort) +
		"\n\nコピー用URL:\n" + m.authURL
}

func (m model) viewVault() string {
	current := m.vaultPath[len(m.vaultPath)-1]
	lines := []string{"vault rootを選択: " + current.Name}
	rows := []string{"このフォルダをvaultに設定"}
	if len(m.vaultPath) > 1 {
		rows = append(rows, "親フォルダへ戻る")
	}
	for _, folder := range m.folders {
		rows = append(rows, "📁 "+folder.Name)
	}
	rendered := make([]string, 0, len(rows))
	for i, row := range rows {
		rendered = append(rendered, renderRow(row, i == m.selected))
	}
	lines = append(lines, visibleListRows(rendered, m.selected, m.listHeight())...)
	return strings.Join(lines, "\n")
}

func (m model) viewExplorer() string {
	current := m.explorerPath[len(m.explorerPath)-1]
	folderLabel := current.Name
	if len(m.explorerPath) == 1 {
		folderLabel += "（ルートフォルダ）"
	}
	lines := []string{"現在のフォルダ：" + folderLabel}
	rows := make([]string, 0, len(m.entries)+1)
	selectedRow := m.selected
	if len(m.explorerPath) == 1 {
		rows = append(rows, "")
		if selectedRow >= 0 {
			selectedRow++
		}
	} else if m.selected < 0 {
		selectedRow = 0
	}
	for i, entry := range m.entries {
		label := entry.Name
		switch entry.Kind {
		case core.EntryFolder:
			label = "📁 " + label
		case core.EntryMD:
			label = "📝 " + label
		case core.EntryOther:
			label = "□ " + label
		}
		rows = append(rows, renderRow(label, i == m.selected))
	}
	lines = append(lines, visibleListRows(rows, selectedRow, m.listHeight())...)
	return strings.Join(lines, "\n")
}

func (m model) viewInputName() string {
	cursor := lipgloss.NewStyle().Reverse(true).Render(" ")
	if m.inputKind == inputFolder {
		return "フォルダ名を入力してください\n\n" + m.inputName + cursor + "\n\n" + m.inputErr
	}
	return "ファイル名を入力してください（.mdは自動付与）\n\n" + m.inputName + cursor + "\n\n" + m.inputErr
}

func (m model) viewEditor() string {
	name := lipgloss.NewStyle().Bold(true).Render(m.editor.name)
	return name + "\n\n" + m.editor.view(m.height-5, m.width-6)
}

func (m model) viewDiscardConfirm() string {
	return m.editor.name + "の変更を破棄しますか？\n\nはい: Enter / y\nいいえ: Esc / n"
}

func (m model) viewReset() string {
	rows := []string{
		renderRow("OAuth認証をリセット", m.resetChoice == resetOAuth),
		renderRow("ルートフォルダをリセット", m.resetChoice == resetVault),
	}
	return "リセットする項目を選んでください\n\n" + strings.Join(rows, "\n") + "\n\nEnter: 選択 / Esc: 戻る"
	return "OAuth認証とvault設定をリセットしますか？\n\nはい: Enter / y\nいいえ: Esc / n"
}

func (m model) viewResetConfirm() string {
	target := "OAuth認証"
	if m.resetChoice == resetVault {
		target = "ルートフォルダ"
	}
	return target + "をリセットしますか？\n\nはい: Enter / y\nいいえ: Esc / n"
}

func renderRow(label string, selected bool) string {
	if selected {
		return lipgloss.NewStyle().Foreground(lipgloss.Color("0")).Background(lipgloss.Color("42")).Padding(0, 1).Render(label)
	}
	return "  " + label
}

func (m model) listHeight() int {
	height := m.height - 7
	if m.status != "" {
		height--
	}
	if m.err != "" {
		height--
	}
	if height < 3 {
		height = 3
	}
	return height
}

func visibleListRows(rows []string, selected, height int) []string {
	if len(rows) <= height || height <= 0 {
		return rows
	}
	if selected < 0 {
		selected = 0
	}
	if selected >= len(rows) {
		selected = len(rows) - 1
	}
	start := selected - height/2
	if start < 0 {
		start = 0
	}
	if start+height > len(rows) {
		start = len(rows) - height
	}
	return rows[start : start+height]
}

func displayWebURL(app *runtime.App) string {
	lanURLs := app.WebLANURLs()
	if len(lanURLs) == 0 {
		return ""
	}
	return lanURLs[0]
}

func editingStatus(name string, isNew bool) string {
	if isNew {
		return name + "を新規作成中"
	}
	return name + "を編集中"
}

func discardedStatus(editor editorState) string {
	return editor.name + "の変更を破棄しました"
}

func savedStatus(msg savedMsg) string {
	if msg.result.Conflict {
		if msg.wasNew {
			return "同名ファイルがあるため " + msg.result.Name + " として新規作成しました"
		}
		return "競合を検知したため " + msg.result.Name + " として別名保存しました"
	}
	if msg.wasNew || msg.result.Created {
		return msg.result.Name + "を新規作成しました"
	}
	return msg.result.Name + "を保存しました"
}

func initializeCmd(app *runtime.App) tea.Cmd {
	return func() tea.Msg {
		if !app.Auth.OAuthClientExists() {
			return setupMsg{}
		}
		if !app.Auth.TokenExists() {
			return needAuthMsg{}
		}
		cfg, err := app.Config()
		if err != nil {
			return explorerLoadedMsg{err: err}
		}
		if cfg.VaultRootID == "" {
			return loadVaultFolders(app, []pathItem{{ID: "root", Name: "マイドライブ"}})
		}
		return loadExplorer(app, []pathItem{{ID: cfg.VaultRootID, Name: cfg.VaultRootName}})
	}
}

func startAuthCmd(app *runtime.App) tea.Cmd {
	return func() tea.Msg {
		session, err := app.Auth.Start(context.Background())
		if err != nil {
			return authStartedMsg{err: err}
		}
		return authStartedMsg{url: session.URL, port: session.Port, session: session}
	}
}

func waitAuthCmd(session *auth.Session) tea.Cmd {
	return func() tea.Msg {
		err := <-session.Done()
		return authDoneMsg{err: err}
	}
}

func loadVaultFoldersCmd(app *runtime.App, path []pathItem) tea.Cmd {
	path = append([]pathItem(nil), path...)
	return func() tea.Msg {
		return loadVaultFolders(app, path)
	}
}

func loadVaultFolders(app *runtime.App, path []pathItem) tea.Msg {
	client, err := app.Drive(context.Background())
	if err != nil {
		return foldersLoadedMsg{err: app.HandleAuthError(err)}
	}
	folders, err := client.ListFolders(context.Background(), path[len(path)-1].ID)
	err = app.HandleAuthError(err)
	return foldersLoadedMsg{path: path, folders: folders, err: err}
}

func loadExplorerCmd(app *runtime.App, path []pathItem) tea.Cmd {
	path = append([]pathItem(nil), path...)
	return func() tea.Msg {
		return loadExplorer(app, path)
	}
}

func loadExplorer(app *runtime.App, path []pathItem) tea.Msg {
	client, err := app.Drive(context.Background())
	if err != nil {
		return explorerLoadedMsg{err: app.HandleAuthError(err)}
	}
	files, err := client.ListChildren(context.Background(), path[len(path)-1].ID)
	if err != nil {
		return explorerLoadedMsg{err: app.HandleAuthError(err)}
	}
	entries := core.BuildExplorerEntries(files, len(path) > 1)
	return explorerLoadedMsg{path: path, entries: entries}
}

func loadFileCmd(app *runtime.App, parentID string, file core.FileMeta) tea.Cmd {
	return func() tea.Msg {
		client, err := app.Drive(context.Background())
		if err != nil {
			return fileLoadedMsg{err: app.HandleAuthError(err)}
		}
		content, meta, err := client.DownloadText(context.Background(), file.ID)
		if err != nil {
			return fileLoadedMsg{err: app.HandleAuthError(err)}
		}
		return fileLoadedMsg{
			name:     meta.Name,
			parentID: parentID,
			content:  content,
			snapshot: &core.FileSnapshot{
				ID:           meta.ID,
				ParentID:     parentID,
				Name:         meta.Name,
				ModifiedTime: meta.ModifiedTime,
				MD5Checksum:  meta.MD5Checksum,
			},
		}
	}
}

func saveEditorCmd(app *runtime.App, editor editorState) tea.Cmd {
	return func() tea.Msg {
		client, err := app.Drive(context.Background())
		if err != nil {
			return savedMsg{err: app.HandleAuthError(err)}
		}
		wasNew := editor.snapshot == nil
		result, err := drive.SaveMarkdown(context.Background(), client, drive.SaveRequest{
			ParentID: editor.parentID,
			Name:     editor.name,
			Content:  editor.value(),
			Snapshot: editor.snapshot,
		})
		err = app.HandleAuthError(err)
		return savedMsg{result: result, wasNew: wasNew, err: err}
	}
}

func createFolderCmd(app *runtime.App, parentID, name string) tea.Cmd {
	return func() tea.Msg {
		client, err := app.Drive(context.Background())
		if err != nil {
			return folderCreatedMsg{err: app.HandleAuthError(err)}
		}
		result, err := drive.CreateFolderUnique(context.Background(), client, parentID, name)
		err = app.HandleAuthError(err)
		return folderCreatedMsg{result: result, err: err}
	}
}

func resetCmd(app *runtime.App, kind resetKind) tea.Cmd {
	return func() tea.Msg {
		if kind == resetOAuth {
			return resetMsg{kind: kind, err: app.ResetAuth()}
		}
		return resetMsg{kind: kind, err: app.ResetVaultRoot()}
	}
}
