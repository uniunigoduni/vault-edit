package tui

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"vaultedit/internal/auth"
	"vaultedit/internal/core"
	"vaultedit/internal/drive"
	"vaultedit/internal/i18n"
	"vaultedit/internal/runtime"
	"vaultedit/internal/setup"
)

type screen int

const (
	screenBoot screen = iota
	screenLanguage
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

type titleMenuChoice int

const (
	menuLanguage titleMenuChoice = iota
	menuResetOAuth
	menuResetVault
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

	language        string
	languageInitial bool
	languageChoice  int
	menuChoice      titleMenuChoice
	resetChoice     resetKind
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
	settings, err := app.WebSettings()
	language := i18n.DefaultLanguage
	languageInitial := true
	if err == nil {
		language = i18n.ValidLanguage(settings.Language)
		languageInitial = strings.TrimSpace(settings.Language) == ""
	}
	screen := screenBoot
	if languageInitial {
		screen = screenLanguage
	}
	return model{
		app:             app,
		screen:          screen,
		language:        language,
		languageInitial: languageInitial,
		languageChoice:  languageChoiceIndex(language),
	}
}

func (m model) Init() tea.Cmd {
	cmds := []tea.Cmd{tea.DisableMouse, tea.EnableBracketedPaste}
	if m.screen != screenLanguage {
		cmds = append(cmds, initializeCmd(m.app, m.language))
	}
	return tea.Batch(cmds...)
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
		m.status = m.tr("status.oauthStarting")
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
		m.status = m.tr("status.openBrowser")
		return m, waitAuthCmd(msg.session)
	case authDoneMsg:
		if msg.err != nil {
			m.err = msg.err.Error()
			return m, nil
		}
		m.status = m.tr("status.authDone")
		m.err = ""
		return m, loadVaultFoldersCmd(m.app, []pathItem{{ID: "root", Name: rootDriveName(m.language)}})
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
		m.status = m.editingStatus(msg.name, false)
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
		m.status = m.savedStatus(msg)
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
		m.status = m.trf("status.folderCreated", msg.result.Name)
		return m, loadExplorerCmd(m.app, m.explorerPath)
	case resetMsg:
		if msg.err != nil {
			m.err = msg.err.Error()
			return m, nil
		}
		if msg.kind == resetOAuth {
			m.status = m.tr("status.oauthReset")
		} else {
			m.status = m.tr("status.vaultReset")
		}
		m.err = ""
		return m, initializeCmd(m.app, m.language)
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
		case screenLanguage:
			return m.updateLanguage(key)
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
	case screenLanguage:
		return m.frame(m.viewLanguage())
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
		return m.frame(m.tr("loading"))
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
	m.status = m.tr("status.oauthRedo")
	return m, startAuthCmd(m.app), true
}

func (m model) updateSetup(key tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch key.String() {
	case "enter", "r":
		return m, initializeCmd(m.app, m.language)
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
		m.menuChoice = menuLanguage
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
		m.menuChoice = menuLanguage
	case "enter":
		if m.selected < 0 {
			m.screen = screenReset
			m.menuChoice = menuLanguage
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
			m.status = m.trf("status.loadingFile", entry.File.Name)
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
				m.inputErr = m.tr("error.folderName")
				return m, nil
			}
			m.screen = screenLoading
			return m, createFolderCmd(m.app, parent, strings.TrimSpace(m.inputName))
		}
		if !core.ValidMarkdownBaseName(m.inputName) {
			m.inputErr = m.tr("error.fileName")
			return m, nil
		}
		name := core.NormalizeMarkdownName(m.inputName)
		m.editor = newEditor(parent, name, "", nil)
		m.screen = screenEditor
		m.status = m.editingStatus(name, true)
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
		m.status = m.trf("status.savingFile", m.editor.name)
		return m, saveEditorCmd(m.app, m.editor)
	case editorDiscard:
		m.screen = screenDiscardConfirm
	}
	return m, nil
}

func (m model) updateDiscardConfirm(key tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch key.String() {
	case "y", "Y", "enter":
		m.status = m.discardedStatus(m.editor)
		return m, loadExplorerCmd(m.app, m.explorerPath)
	case "n", "N", "esc":
		m.screen = screenEditor
		m.status = m.editingStatus(m.editor.name, m.editor.snapshot == nil)
	}
	return m, nil
}

func (m model) updateReset(key tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch key.String() {
	case "up", "down":
		if key.String() == "up" {
			if m.menuChoice == menuLanguage {
				m.menuChoice = menuResetVault
			} else {
				m.menuChoice--
			}
		} else {
			if m.menuChoice == menuResetVault {
				m.menuChoice = menuLanguage
			} else {
				m.menuChoice++
			}
		}
	case "enter":
		if m.menuChoice == menuLanguage {
			m.screen = screenLanguage
			m.languageInitial = false
			m.languageChoice = languageChoiceIndex(m.language)
			return m, nil
		}
		if m.menuChoice == menuResetOAuth {
			m.resetChoice = resetOAuth
		} else {
			m.resetChoice = resetVault
		}
		m.screen = screenResetConfirm
	case "esc", "n", "N":
		m.screen = screenExplorer
		if len(m.explorerPath) == 0 {
			m.screen = screenVault
		}
	}
	return m, nil
}

func (m model) updateLanguage(key tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch key.String() {
	case "up", "down":
		if m.languageChoice == 0 {
			m.languageChoice = 1
		} else {
			m.languageChoice = 0
		}
	case "enter":
		next := languageIDAt(m.languageChoice)
		if err := m.app.SaveLanguage(next); err != nil {
			m.err = err.Error()
			return m, nil
		}
		m.language = next
		m.status = m.tr("status.languageChanged")
		m.err = ""
		if m.languageInitial {
			m.languageInitial = false
			return m, initializeCmd(m.app, m.language)
		}
		m.screen = screenReset
	case "esc":
		if m.languageInitial {
			return m, nil
		}
		m.screen = screenReset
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
			out.WriteString(m.tr("web.morePrefix"))
			out.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("39")).Render(strconv.Itoa(len(lanURLs) - 1)))
			out.WriteString(m.tr("web.moreSuffix"))
		}
		out.WriteString("\n")
	}
	out.WriteString(m.tr("web.password"))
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

func (m model) viewLanguage() string {
	rows := []string{
		renderRow("Japanese", m.languageChoice == 0),
		renderRow("English", m.languageChoice == 1),
	}
	help := "Enter: Select"
	if !m.languageInitial {
		help += " / Esc: Back"
	}
	return "Language\n\n" + strings.Join(rows, "\n") + "\n\n" + help
}

func (m model) viewSetup() string {
	return setup.Plain(m.app.Paths.OAuthClientFile, m.language)
}

func (m model) viewAuth() string {
	if m.authURL == "" {
		return m.tr("auth.preparing")
	}
	return setup.CLIAuthHint(displayWebURL(m.app), m.app.Paths.AuthURLFile, m.authPort, m.language) +
		"\n\n" + m.tr("auth.copyURL") + "\n" + m.authURL
}

func (m model) viewVault() string {
	current := m.vaultPath[len(m.vaultPath)-1]
	lines := []string{m.trf("vault.title", current.Name)}
	rows := []string{m.tr("vault.selectCurrent")}
	if len(m.vaultPath) > 1 {
		rows = append(rows, m.tr("common.up"))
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
		folderLabel += m.tr("explorer.rootSuffix")
	}
	lines := []string{m.trf("explorer.current", folderLabel)}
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
		label := m.explorerEntryLabel(entry)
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
		return m.tr("input.folder") + "\n\n" + m.inputName + cursor + "\n\n" + m.inputErr
	}
	return m.tr("input.file") + "\n\n" + m.inputName + cursor + "\n\n" + m.inputErr
}

func (m model) viewEditor() string {
	name := lipgloss.NewStyle().Bold(true).Render(m.editor.name)
	return name + "\n\n" + m.editor.view(m.height-5, m.width-6, m.language)
}

func (m model) viewDiscardConfirm() string {
	return m.trf("discard.confirm", m.editor.name) + "\n\n" + m.tr("confirm.help")
}

func (m model) viewReset() string {
	rows := []string{
		renderRow("Language", m.menuChoice == menuLanguage),
		renderRow(m.tr("menu.resetOAuth"), m.menuChoice == menuResetOAuth),
		renderRow(m.tr("menu.resetVault"), m.menuChoice == menuResetVault),
	}
	return strings.Join(rows, "\n") + "\n\n" + m.tr("menu.help")
}

func (m model) viewResetConfirm() string {
	target := m.tr("target.oauth")
	if m.resetChoice == resetVault {
		target = m.tr("target.vault")
	}
	return m.trf("reset.confirm", target) + "\n\n" + m.tr("confirm.help")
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

func (m model) explorerEntryLabel(entry core.ExplorerEntry) string {
	if !i18n.IsEnglish(m.language) {
		return entry.Name
	}
	switch entry.Kind {
	case core.EntryParent:
		return "up"
	case core.EntryNewFolder:
		return "new folder"
	case core.EntryNewMD:
		return "new md"
	default:
		return entry.Name
	}
}

func (m model) editingStatus(name string, isNew bool) string {
	if isNew {
		return m.trf("status.creating", name)
	}
	return m.trf("status.editing", name)
}

func (m model) discardedStatus(editor editorState) string {
	return m.trf("status.discarded", editor.name)
}

func (m model) savedStatus(msg savedMsg) string {
	if msg.result.Conflict {
		if msg.wasNew {
			return m.trf("status.saveConflictNew", msg.result.Name)
		}
		return m.trf("status.saveConflictExisting", msg.result.Name)
	}
	if msg.wasNew || msg.result.Created {
		return m.trf("status.createdFile", msg.result.Name)
	}
	return m.trf("status.savedFile", msg.result.Name)
}

func (m model) trf(key string, args ...any) string {
	return fmt.Sprintf(m.tr(key), args...)
}

func (m model) tr(key string) string {
	if i18n.IsEnglish(m.language) {
		switch key {
		case "loading":
			return "Loading..."
		case "status.oauthStarting":
			return "Starting OAuth authentication"
		case "status.openBrowser":
			return "Authenticate in your browser"
		case "status.authDone":
			return "Authentication completed"
		case "status.oauthRedo":
			return "Please authenticate with OAuth again"
		case "status.folderCreated":
			return "Created folder: %s"
		case "status.oauthReset":
			return "OAuth authentication was reset"
		case "status.vaultReset":
			return "Root folder was reset"
		case "status.loadingFile":
			return "Loading %s"
		case "status.savingFile":
			return "Saving %s"
		case "status.languageChanged":
			return "Language was changed"
		case "status.creating":
			return "Creating %s"
		case "status.editing":
			return "Editing %s"
		case "status.discarded":
			return "Discarded changes to %s"
		case "status.saveConflictNew":
			return "A file with the same name exists, so %s was created instead"
		case "status.saveConflictExisting":
			return "A conflict was detected, so %s was saved as a separate file"
		case "status.createdFile":
			return "Created %s"
		case "status.savedFile":
			return "Saved %s"
		case "web.morePrefix":
			return " plus "
		case "web.moreSuffix":
			return " more"
		case "web.password":
			return "Web login password: "
		case "auth.preparing":
			return "Preparing OAuth authentication..."
		case "auth.copyURL":
			return "Copy URL:"
		case "vault.title":
			return "Select vault root: %s"
		case "vault.selectCurrent":
			return "Use this folder as vault root"
		case "common.up":
			return "up"
		case "explorer.rootSuffix":
			return " (root folder)"
		case "explorer.current":
			return "Current folder: %s"
		case "input.folder":
			return "Enter folder name"
		case "input.file":
			return "Enter file name (.md is added automatically)"
		case "error.folderName":
			return "Enter a folder name. Path separators cannot be used."
		case "error.fileName":
			return "Enter a file name. Path separators cannot be used."
		case "discard.confirm":
			return "Discard changes to %s?"
		case "confirm.help":
			return "Yes: Enter / y\nNo: Esc / n"
		case "menu.resetOAuth":
			return "Reset OAuth authentication"
		case "menu.resetVault":
			return "Reset root folder"
		case "menu.help":
			return "Enter: Select / Esc: Back"
		case "target.oauth":
			return "OAuth authentication"
		case "target.vault":
			return "root folder"
		case "reset.confirm":
			return "Reset %s?"
		}
	}
	switch key {
	case "loading":
		return "読み込み中..."
	case "status.oauthStarting":
		return "OAuth認証を開始しています"
	case "status.openBrowser":
		return "ブラウザで認証してください"
	case "status.authDone":
		return "認証が完了しました"
	case "status.oauthRedo":
		return "OAuth認証をやり直してください"
	case "status.folderCreated":
		return "フォルダを作成しました: %s"
	case "status.oauthReset":
		return "OAuth認証をリセットしました"
	case "status.vaultReset":
		return "ルートフォルダをリセットしました"
	case "status.loadingFile":
		return "%sを読み込んでいます"
	case "status.savingFile":
		return "%sを保存しています"
	case "status.languageChanged":
		return "言語を変更しました"
	case "status.creating":
		return "%sを新規作成中"
	case "status.editing":
		return "%sを編集中"
	case "status.discarded":
		return "%sの変更を破棄しました"
	case "status.saveConflictNew":
		return "同名ファイルがあるため %s として新規作成しました"
	case "status.saveConflictExisting":
		return "競合を検知したため %s として別名保存しました"
	case "status.createdFile":
		return "%sを新規作成しました"
	case "status.savedFile":
		return "%sを保存しました"
	case "web.morePrefix":
		return " ほか"
	case "web.moreSuffix":
		return "件"
	case "web.password":
		return "Webログインパスワード: "
	case "auth.preparing":
		return "OAuth認証を準備しています..."
	case "auth.copyURL":
		return "コピー用URL:"
	case "vault.title":
		return "vault rootを選択: %s"
	case "vault.selectCurrent":
		return "このフォルダをvaultに設定"
	case "common.up":
		return "親フォルダへ戻る"
	case "explorer.rootSuffix":
		return "（ルートフォルダ）"
	case "explorer.current":
		return "現在のフォルダ：%s"
	case "input.folder":
		return "フォルダ名を入力してください"
	case "input.file":
		return "ファイル名を入力してください（.mdは自動付与）"
	case "error.folderName":
		return "フォルダ名を入力してください。パス区切り文字は使えません。"
	case "error.fileName":
		return "ファイル名を入力してください。パス区切り文字は使えません。"
	case "discard.confirm":
		return "%sの変更を破棄しますか？"
	case "confirm.help":
		return "はい: Enter / y\nいいえ: Esc / n"
	case "menu.resetOAuth":
		return "OAuth認証をリセット"
	case "menu.resetVault":
		return "ルートフォルダをリセット"
	case "menu.help":
		return "Enter: 選択 / Esc: 戻る"
	case "target.oauth":
		return "OAuth認証"
	case "target.vault":
		return "ルートフォルダ"
	case "reset.confirm":
		return "%sをリセットしますか？"
	}
	return key
}

func languageChoiceIndex(language string) int {
	if i18n.IsEnglish(language) {
		return 1
	}
	return 0
}

func languageIDAt(index int) string {
	if index == 1 {
		return i18n.English
	}
	return i18n.DefaultLanguage
}

func rootDriveName(language string) string {
	if i18n.IsEnglish(language) {
		return "My Drive"
	}
	return "マイドライブ"
}

func initializeCmd(app *runtime.App, language string) tea.Cmd {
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
			return loadVaultFolders(app, []pathItem{{ID: "root", Name: rootDriveName(language)}})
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
