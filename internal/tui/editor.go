package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/mattn/go-runewidth"

	"vaultedit/internal/core"
	"vaultedit/internal/i18n"
)

type editorAction int

const (
	editorNoop editorAction = iota
	editorSave
	editorDiscard
)

type editorState struct {
	parentID string
	name     string
	content  string
	snapshot *core.FileSnapshot

	lines        []string
	cursorLine   int
	cursorColumn int
	toolbar      bool
	toolbarIndex int
}

type visualSegment struct {
	text  string
	start int
	end   int
}

func newEditor(parentID, name, content string, snapshot *core.FileSnapshot) editorState {
	lines := strings.Split(content, "\n")
	if len(lines) == 0 {
		lines = []string{""}
	}
	return editorState{
		parentID: parentID,
		name:     name,
		content:  content,
		snapshot: snapshot,
		lines:    lines,
	}
}

func (e editorState) value() string {
	return strings.Join(e.lines, "\n")
}

func (e editorState) update(key string) (editorState, editorAction) {
	if e.toolbar {
		switch key {
		case "left", "right":
			if e.toolbarIndex == 0 {
				e.toolbarIndex = 1
			} else {
				e.toolbarIndex = 0
			}
		case "down":
			e.toolbar = false
		case "enter":
			if e.toolbarIndex == 0 {
				return e, editorSave
			}
			return e, editorDiscard
		}
		return e, editorNoop
	}

	switch key {
	case "up":
		if e.cursorLine == 0 {
			e.toolbar = true
			e.toolbarIndex = 0
			return e, editorNoop
		}
		e.cursorLine--
		e.clampColumn()
	case "down":
		if e.cursorLine < len(e.lines)-1 {
			e.cursorLine++
			e.clampColumn()
		}
	case "left":
		if e.cursorColumn > 0 {
			e.cursorColumn--
		} else if e.cursorLine > 0 {
			e.cursorLine--
			e.cursorColumn = len([]rune(e.lines[e.cursorLine]))
		}
	case "right":
		if e.cursorColumn < len([]rune(e.lines[e.cursorLine])) {
			e.cursorColumn++
		} else if e.cursorLine < len(e.lines)-1 {
			e.cursorLine++
			e.cursorColumn = 0
		}
	case "enter":
		line := []rune(e.lines[e.cursorLine])
		left := string(line[:e.cursorColumn])
		right := string(line[e.cursorColumn:])
		e.lines[e.cursorLine] = left
		next := append([]string{right}, e.lines[e.cursorLine+1:]...)
		e.lines = append(e.lines[:e.cursorLine+1], next...)
		e.cursorLine++
		e.cursorColumn = 0
	case "backspace":
		if e.cursorColumn > 0 {
			line := []rune(e.lines[e.cursorLine])
			line = append(line[:e.cursorColumn-1], line[e.cursorColumn:]...)
			e.lines[e.cursorLine] = string(line)
			e.cursorColumn--
		} else if e.cursorLine > 0 {
			prevLen := len([]rune(e.lines[e.cursorLine-1]))
			e.lines[e.cursorLine-1] += e.lines[e.cursorLine]
			e.lines = append(e.lines[:e.cursorLine], e.lines[e.cursorLine+1:]...)
			e.cursorLine--
			e.cursorColumn = prevLen
		}
	case "delete":
		line := []rune(e.lines[e.cursorLine])
		if e.cursorColumn < len(line) {
			line = append(line[:e.cursorColumn], line[e.cursorColumn+1:]...)
			e.lines[e.cursorLine] = string(line)
		} else if e.cursorLine < len(e.lines)-1 {
			e.lines[e.cursorLine] += e.lines[e.cursorLine+1]
			e.lines = append(e.lines[:e.cursorLine+1], e.lines[e.cursorLine+2:]...)
		}
	}
	return e, editorNoop
}

func (e editorState) insert(s string) editorState {
	for _, r := range s {
		if r == '\r' || r == '\n' {
			continue
		}
		line := []rune(e.lines[e.cursorLine])
		line = append(line[:e.cursorColumn], append([]rune{r}, line[e.cursorColumn:]...)...)
		e.lines[e.cursorLine] = string(line)
		e.cursorColumn++
	}
	return e
}

func (e *editorState) clampColumn() {
	max := len([]rune(e.lines[e.cursorLine]))
	if e.cursorColumn > max {
		e.cursorColumn = max
	}
}

func (e editorState) view(height, width int, language string) string {
	var out strings.Builder
	saveLabel := "保存"
	discardLabel := "戻る"
	if i18n.IsEnglish(language) {
		saveLabel = "Save"
		discardLabel = "Back"
	}
	save := buttonStyle(e.toolbar && e.toolbarIndex == 0).Render(saveLabel)
	discard := buttonStyle(e.toolbar && e.toolbarIndex == 1).Render(discardLabel)
	out.WriteString(save + "  " + discard + "\n\n")

	bodyHeight := height - 4
	if bodyHeight < 3 {
		bodyHeight = 3
	}
	wrapWidth := width - 4
	if wrapWidth < 16 {
		wrapWidth = 16
	}

	rows, cursorRow := e.visualRows(wrapWidth)
	start := 0
	if !e.toolbar && cursorRow >= bodyHeight {
		start = cursorRow - bodyHeight + 1
	}
	end := start + bodyHeight
	if end > len(rows) {
		end = len(rows)
	}
	for i := start; i < end; i++ {
		out.WriteString(rows[i])
		if i < end-1 {
			out.WriteByte('\n')
		}
	}
	return out.String()
}

func (e editorState) visualRows(width int) ([]string, int) {
	rows := make([]string, 0, len(e.lines))
	cursorRow := 0
	for lineIndex, line := range e.lines {
		runes := []rune(line)
		if len(runes) == 0 {
			prefix := "  "
			if lineIndex == e.cursorLine && !e.toolbar {
				prefix = "> "
				cursorRow = len(rows)
			}
			rows = append(rows, prefix+renderMarkdownSegment(line, "", 0, lineIndex == e.cursorLine && !e.toolbar, e.cursorColumn))
			continue
		}
		for _, segment := range wrapLineByDisplayWidth(line, width) {
			isCursorLine := lineIndex == e.cursorLine && !e.toolbar
			cursorHere := isCursorLine && e.cursorColumn >= segment.start && (e.cursorColumn < segment.end || segment.end == len(runes))
			if cursorHere {
				cursorRow = len(rows)
			}
			prefix := "  "
			if isCursorLine && segment.start == 0 {
				prefix = "> "
			} else if isCursorLine {
				prefix = "│ "
			}
			rows = append(rows, prefix+renderMarkdownSegment(line, segment.text, segment.start, cursorHere, e.cursorColumn))
		}
	}
	if len(rows) == 0 {
		rows = append(rows, "")
	}
	return rows, cursorRow
}

func wrapLineByDisplayWidth(line string, width int) []visualSegment {
	if width < 1 {
		width = 1
	}
	runes := []rune(line)
	if len(runes) == 0 {
		return []visualSegment{{text: "", start: 0, end: 0}}
	}
	segments := make([]visualSegment, 0, runewidth.StringWidth(line)/width+1)
	start := 0
	cells := 0
	for i, r := range runes {
		runeCells := runeCellWidth(r)
		if cells > 0 && cells+runeCells > width {
			segments = append(segments, visualSegment{
				text:  string(runes[start:i]),
				start: start,
				end:   i,
			})
			start = i
			cells = 0
		}
		cells += runeCells
	}
	segments = append(segments, visualSegment{
		text:  string(runes[start:]),
		start: start,
		end:   len(runes),
	})
	return segments
}

func runeCellWidth(r rune) int {
	if r == '\t' {
		return 4
	}
	width := runewidth.RuneWidth(r)
	if width < 0 {
		return 0
	}
	return width
}

func buttonStyle(selected bool) lipgloss.Style {
	if selected {
		return lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("0")).Background(lipgloss.Color("42")).Padding(0, 1)
	}
	return lipgloss.NewStyle().Foreground(lipgloss.Color("252")).Background(lipgloss.Color("238")).Padding(0, 1)
}

func renderMarkdownSegment(fullLine, segment string, segmentStart int, cursor bool, cursorColumn int) string {
	style := lipgloss.NewStyle().Foreground(lipgloss.Color("252"))
	if isMarkdownHeading(fullLine) {
		style = lipgloss.NewStyle().Foreground(lipgloss.Color("42"))
	}
	if !cursor {
		return style.Render(segment)
	}
	runes := []rune(segment)
	localColumn := cursorColumn - segmentStart
	if localColumn < 0 {
		localColumn = 0
	}
	if localColumn > len(runes) {
		localColumn = len(runes)
	}
	left := style.Render(string(runes[:localColumn]))
	right := style.Render(string(runes[localColumn:]))
	return left + lipgloss.NewStyle().Reverse(true).Render(" ") + right
}

func isMarkdownHeading(line string) bool {
	spaces := 0
	for spaces < len(line) && spaces < 3 && line[spaces] == ' ' {
		spaces++
	}
	line = line[spaces:]
	count := 0
	for count < len(line) && count < 6 && line[count] == '#' {
		count++
	}
	if count == 0 {
		return false
	}
	return len(line) == count || line[count] == ' ' || line[count] == '\t'
}
