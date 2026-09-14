package views

import (
	"strconv"
	"time"

	key "charm.land/bubbles/v2/key"
	textarea "charm.land/bubbles/v2/textarea"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/thomasmckinstry/ouevre/Views/Partials"
	database "github.com/thomasmckinstry/ouevre/db"
	"github.com/thomasmckinstry/ouevre/models"
	. "github.com/thomasmckinstry/ouevre/utils" // Used for Focused/Unfocused values
)

var (
	tabStyle lipgloss.Style = lipgloss.NewStyle().
			BorderStyle(lipgloss.NormalBorder()).
			BorderBottom(true).
			BorderForeground(Unfocused)

	tabsStyle lipgloss.Style = lipgloss.NewStyle().
			BorderStyle(lipgloss.NormalBorder()).
			BorderTop(true).
			MarginLeft(1).
			MarginRight(1).
			BorderForeground(Unfocused)

	displayStyle lipgloss.Style = lipgloss.NewStyle().
			BorderStyle(lipgloss.DoubleBorder()).
			BorderTop(true).
			BorderForeground(Unfocused)

	entryContentStyle lipgloss.Style = lipgloss.NewStyle().
				MarginRight(1)

	detailsStyle lipgloss.Style = lipgloss.NewStyle().
			BorderStyle(lipgloss.NormalBorder()).
			BorderRight(true).
			MarginRight(1).
			BorderForeground(Unfocused)

	arrowStyle lipgloss.Style = lipgloss.NewStyle().
			PaddingLeft(1).
			PaddingRight(1).
			Foreground(Unfocused)
)

type entry struct {
	content, date string
	id            int
}

type WorkPageModel struct {
	work          *partials.WorkFormModel
	currWorkId    int
	textArea      textarea.Model
	notes         []models.Note
	reviews       []models.Review
	writingMode   string
	focused       bool
	writing       bool
	width, height int
	tabCursor     int
	mainCursor    int
	notesCursor   int
	reviewsCursor int
	entryCursor   int
	rightCursor   int
	writingCursor int
	displayCursor int
}

type workKeyMap struct {
	TopLevelUp    key.Binding
	TopLevelDown  key.Binding
	TopLevelLeft  key.Binding
	TopLevelRight key.Binding
	Confirm       key.Binding
	Up            key.Binding
	Down          key.Binding
	Left          key.Binding
	Right         key.Binding
	Exit          key.Binding
}

const (
	work int = iota
	tabs
	add
	del
	mainCursorCount
)

const (
	note int = iota
	review
)

const (
	header int = iota
	display
	rightCursorCount
)

var writeHeader = []string{"NOTE", "REVIEW"}

var defaultWorkMap = workKeyMap{
	TopLevelUp: key.NewBinding(key.WithKeys("ctrl+k"),
		key.WithHelp("ctrl+k", "Navigate up between forms.")),
	TopLevelDown: key.NewBinding(key.WithKeys("ctrl+j"),
		key.WithHelp("ctrl+j", "Navigate down between forms.")),
	TopLevelLeft: key.NewBinding(key.WithKeys("ctrl+h"),
		key.WithHelp("ctrl+h", "Navigate left between forms.")),
	TopLevelRight: key.NewBinding(key.WithKeys("ctrl+l"),
		key.WithHelp("ctrl+l", "Navigate right between forms.")),
	Left: key.NewBinding(key.WithKeys("h", "left"),
		key.WithHelp("h/left", "Navigate left within a form.")),
	Right: key.NewBinding(key.WithKeys("l", "right"),
		key.WithHelp("l/right", "Navigate right within a form.")),
	Up: key.NewBinding(key.WithKeys("k", "up"),
		key.WithHelp("k/up", "Navigate up within a form.")),
	Down: key.NewBinding(key.WithKeys("j", "down"),
		key.WithHelp("j/down", "Navigate down within a form.")),
	Confirm: key.NewBinding(key.WithKeys("enter"),
		key.WithHelp("enter", "Confirm an input.")),
	Exit: key.NewBinding(key.WithKeys("esc"),
		key.WithHelp("esc", "Exit or cancel an input.")),
}

func (m *WorkPageModel) resetCursors() {
	m.tabCursor = 0
	m.mainCursor = 0
	m.entryCursor = 0
	m.rightCursor = 0
	m.writingCursor = 0
	m.displayCursor = 0

}

func InitialWorkPage(width, height int) *WorkPageModel {
	workForm := partials.InitialWorkFormModel(22, height)

	ti := textarea.New()
	ti.SetWidth(width - 1)
	ti.SetHeight(height - 5)
	ti.SetVirtualCursor(false)
	ti.SetStyles(textarea.DefaultStyles(true)) // default to dark styles.

	return &WorkPageModel{
		work:     workForm,
		textArea: ti,
		width:    width,
		height:   height,
	}
}

func (m *WorkPageModel) SetWork(workDetails []string) {
}

func (m *WorkPageModel) Init() tea.Cmd {
	return nil
}

func (m *WorkPageModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var (
		cmd, cmds tea.Cmd
	)

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.work, cmd = m.work.Update(msg)
		m.width = msg.Width
		m.height = msg.Height
		m.textArea.SetWidth(msg.Width - 1)
		m.textArea.SetHeight(msg.Height - 5)
	case models.WorkDetails:
		m.notes = []models.Note{}
		m.reviews = []models.Review{}
		_, cmd = m.work.Update(msg)
		DebugLog("WorkDetails: ", msg)
		client := database.GetClient()

		id, err := strconv.Atoi(msg[len(msg)-1])
		CheckError("Failed to convert work_id:", err)
		m.reviews = client.GetReviews(id)
		m.notes = client.GetNotes(id)
		m.currWorkId = id

	case tea.KeyMsg:
		switch {
		case key.Matches(msg, defaultWorkMap.Confirm):
			if m.mainCursor == work && !m.focused && !m.writing {
				m.focused = true
			} else if m.mainCursor == add && m.rightCursor == header && !m.writing {
				m.writing = true
				m.writingMode = "ADD"
				return m, cmds
			} else if m.writing && m.writingCursor == 0 && !m.textArea.Focused() {
				m.textArea.Focus()
				return m, cmd
			} else if m.writing && m.writingCursor == 1 {
				content := m.textArea.Value()
				client := database.GetClient()
				m.writing = false
				date := time.Now().Format(time.DateOnly)
				if m.writingMode == "ADD" {
					if m.tabCursor == 0 {
						client.AddNote(content, m.currWorkId)
						m.notes = append(m.notes, models.Note{Content: content, Date: date})
					} else {
						client.AddReview(content, m.currWorkId)
						m.reviews = append(m.reviews, models.Review{Content: content, Date: date})
					}
				} else {
					if m.tabCursor == 0 {
						client.EditNote(content, m.currWorkId, m.notesCursor)
						m.notes[m.notesCursor] = models.Note{Content: content, Date: date, Id: m.notes[m.notesCursor].Id}
					} else {
						client.EditReview(content, m.currWorkId, m.reviewsCursor)
						m.reviews[m.reviewsCursor] = models.Review{Content: content, Date: date, Id: m.reviews[m.reviewsCursor].Id}
					}

				}
				m.textArea.Reset()
				m.writingCursor = 0
			} else if m.rightCursor == display && m.mainCursor != work && m.entryCursor == 1 {
				client := database.GetClient()
				var (
					index, id int
				)
				switch m.tabCursor {
				case note:
					client.DeleteNote(m.notesCursor)
					index = m.notesCursor
					id = m.notes[m.notesCursor].Id
					DebugLog("Deleting note: ", id)
					m.notes = append(m.notes[:index], m.notes[index+1:]...)
					if m.notesCursor > 0 {
						m.notesCursor--
					}
				case review:
					client.DeleteReview(m.reviewsCursor)
					index = m.reviewsCursor
					id = m.reviews[m.reviewsCursor].Id
					m.reviews = append(m.reviews[:index], m.reviews[index+1:]...)
					if m.reviewsCursor > 0 {
						m.reviewsCursor--
					}
				}
			} else if m.rightCursor == display && m.mainCursor != work && m.entryCursor == 0 {
				m.writing = true
				m.writingMode = "EDIT"
				if m.tabCursor == 0 {
					m.textArea.SetValue(m.notes[m.entryCursor].Content)
				} else {
					m.textArea.SetValue(m.reviews[m.entryCursor].Content)
				}
			} else if m.rightCursor != display && m.mainCursor == del {
				cmd = func() tea.Msg {
					return models.ConfirmationMsg{
						Function: func() tea.Cmd {
							var cmds tea.Cmd
							DebugLog("Deleting work: ", m.currWorkId)
							client := database.GetClient()
							client.DeleteWork(m.currWorkId)
							m.resetCursors()
							cmds = tea.Batch(cmds, func() tea.Msg { return models.DeleteWorkMsg(m.currWorkId) })
							return cmds
						},
						Msg: lipgloss.Sprintf("Delete work %d?", m.currWorkId),
					}
				}
			} else if m.mainCursor == work {
				m.work, cmd = m.work.Update(msg)
				var ok bool
				var workMsg []string
				if cmd != nil {
					workMsg, ok = cmd().(models.NewWorkMsg)
				}
				if ok {
					cmd = nil
					DebugLog("addPage got NewWorkMsg: ", msg)
					// ADDING TO DATABASE
					client := database.GetClient()

					statusInt, err := strconv.Atoi(workMsg[StatusForm])
					CheckError("Failed to convert string to int: ", err)
					client.UpdateWork(workMsg[TitleForm], workMsg[MediumForm], workMsg[TagsForm], workMsg[YearForm], statusInt, m.currWorkId)

					cmd = func() tea.Msg { return models.DeleteWorkMsg(m.currWorkId) }
					cmds = tea.Batch(cmds, cmd)
					cmd = func() tea.Msg { return models.NewWorkMsg(append(workMsg, strconv.Itoa(m.currWorkId))) }
					DebugLog("Created DeleteWorkMsg: ", m.currWorkId)
				}
			}
			cmds = tea.Batch(cmds, cmd)
		case key.Matches(msg, defaultWorkMap.Exit):
			if m.mainCursor == work {
				_, cmd = m.work.Update(msg)
				if cmd != nil {
					_, ok := cmd().(models.ViewMsg)
					if ok && m.focused {
						cmd = nil
						m.focused = false
					} else if !m.focused {
						m.work.ClearComponents()
					}
				}
			} else if m.writing {
				if m.textArea.Focused() {
					m.textArea.Blur()
				} else {
					m.writing = false
					m.writingCursor = 0
					m.textArea.Reset()
				}
			} else {
				m.resetCursors()
				cmd = func() tea.Msg { return models.ViewMsg(0) }
			}
		case key.Matches(msg, defaultWorkMap.TopLevelRight):
			if m.mainCursor < mainCursorCount-1 && !m.focused {
				m.mainCursor++
			} else if m.mainCursor == work {
				_, cmd = m.work.Update(msg)
			}
		case key.Matches(msg, defaultWorkMap.TopLevelLeft):
			if m.rightCursor == display {
				m.mainCursor = 0
			} else if m.mainCursor > work && !m.writing {
				m.mainCursor--
				_, cmd = m.work.Update(msg)
				cmds = tea.Batch(cmds, cmd)
			} else if m.focused {
				_, cmd = m.work.Update(msg)
			}
		case key.Matches(msg, defaultWorkMap.TopLevelDown):
			if m.mainCursor > work && m.rightCursor < display && !m.writing {
				m.rightCursor++
			} else if m.focused {
				_, cmd = m.work.Update(msg)
			} else if m.writing && !m.textArea.Focused() && m.writingCursor == 0 {
				m.writingCursor++
			}
		case key.Matches(msg, defaultWorkMap.TopLevelUp):
			if m.mainCursor > work && m.rightCursor > header && !m.writing {
				m.rightCursor--
			} else if m.focused {
				_, cmd = m.work.Update(msg)
			} else if m.writing && m.writingCursor > 0 {
				m.writingCursor--
			}
		case key.Matches(msg, defaultWorkMap.Left):
			if m.mainCursor == tabs && m.rightCursor == header && !m.writing {
				m.tabCursor = 0
			} else if m.focused {
				_, cmd = m.work.Update(msg)
			} else if m.rightCursor == display && m.mainCursor != work {
				switch m.tabCursor {
				case note:
					if m.notesCursor > 0 {
						m.notesCursor--
					}
				case review:
					if m.reviewsCursor > 0 {
						m.reviewsCursor--
					}
				}
			}
		case key.Matches(msg, defaultWorkMap.Right):
			if m.mainCursor == tabs && m.rightCursor == header && !m.writing {
				m.tabCursor = 1
			} else if m.focused {
				_, cmd = m.work.Update(msg)
			} else if m.rightCursor == display && m.mainCursor != work {
				switch m.tabCursor {
				case note:
					if m.notesCursor < len(m.notes)-1 {
						m.notesCursor++
					}
				case review:
					if m.reviewsCursor < len(m.reviews)-1 {
						m.reviewsCursor++
					}
				}
			}
		case key.Matches(msg, defaultWorkMap.Up):
			if m.mainCursor == work && m.focused {
				_, cmd = m.work.Update(msg)
			} else if m.rightCursor == 1 && m.entryCursor == 1 {
				m.entryCursor--
			}
		case key.Matches(msg, defaultWorkMap.Down):
			if m.mainCursor == work && m.focused {
				_, cmd = m.work.Update(msg)
			} else if m.rightCursor == display && m.entryCursor == 0 {
				m.entryCursor++
			}
		default:
			if m.mainCursor == work && m.focused {
				_, cmd = m.work.Update(msg)
			}
		}
	default:
		m.textArea, cmd = m.textArea.Update(msg)
	}

	if m.textArea.Focused() {
		m.textArea, cmd = m.textArea.Update(msg)
	}

	cmds = tea.Batch(cmds, cmd)
	return m, cmds
}

func (m *WorkPageModel) View() tea.View {
	var (
		c *tea.Cursor
		v tea.View
		s string
	)

	if m.writing {
		writingHeader := m.writingMode + " " + writeHeader[m.tabCursor]
		textarea := RenderFocused(tabsStyle, m.textArea.View(), m.writingCursor == 0)
		button := RenderFocused(ButtonStyle, "CONFIRM", m.writingCursor == 1)

		s = lipgloss.JoinVertical(lipgloss.Center, writingHeader, textarea, button)

		v = tea.NewView(s)
		c = m.textArea.Cursor()
		if c != nil {
			c.Y += 2
			c.X += 1
		}
		v.Cursor = c
		v.AltScreen = true
		return v
	}

	workView := m.work.View()
	c = workView.Cursor
	if c != nil {
		c.Y += 1
		c.X += 1
	}
	details := workView.Content
	isFocused := m.focused
	details = RenderFocused(tabsStyle, details, isFocused)

	isSelected := m.mainCursor == work
	details = RenderFocused(detailsStyle.Height(m.height), details, isSelected)

	s = lipgloss.JoinHorizontal(lipgloss.Top, s, details)

	headerContent := "DELETE"
	isFocused = m.mainCursor == del && m.rightCursor == header
	headerContent = RenderFocused(ButtonStyle, headerContent, isFocused)
	isFocused = m.mainCursor == add && m.rightCursor == header
	headerContent = lipgloss.JoinHorizontal(lipgloss.Top, RenderFocused(ButtonStyle, "ADD", isFocused), headerContent)

	renderedTabs := []string{}
	tabsArr := []string{"NOTES", "REVIEWS"}
	for i, tab := range tabsArr {
		tab = lipgloss.PlaceHorizontal(9, lipgloss.Center, tab)
		isFocused = m.tabCursor == i
		renderedTabs = append(renderedTabs, RenderFocused(tabStyle, tab, isFocused))
	}

	tabsContent := lipgloss.JoinHorizontal(lipgloss.Top, renderedTabs[0], " ", renderedTabs[1])
	isFocused = m.mainCursor == tabs && m.rightCursor == header
	tabsContent = RenderFocused(tabsStyle, tabsContent, isFocused)

	headerContent = lipgloss.JoinHorizontal(lipgloss.Top, tabsContent, headerContent)

	var displayContent, position string
	var currEntry entry
	var hasEntry bool
	if m.tabCursor == 0 && len(m.notes) > 0 {
		note := m.notes[m.notesCursor]
		currEntry = entry{content: note.Content, date: note.Date, id: note.Id}
		hasEntry = true
		position = lipgloss.PlaceVertical(m.height-11, lipgloss.Bottom, strconv.Itoa(m.notesCursor+1)+"/"+strconv.Itoa(len(m.notes)))
	} else if m.tabCursor == 1 && len(m.reviews) > 0 {
		review := m.reviews[m.reviewsCursor]
		currEntry = entry{content: review.Content, date: review.Date, id: review.Id}
		hasEntry = true
		position = lipgloss.PlaceVertical(m.height-11, lipgloss.Bottom, strconv.Itoa(m.reviewsCursor+1)+"/"+strconv.Itoa(len(m.reviews)))
	}

	if hasEntry {
		var date string
		if currEntry.date != "" {
			date = currEntry.date[:10]
		}
		isFocused = m.rightCursor == display && m.entryCursor == 0
		editBtn := RenderFocused(ButtonStyle, "EDIT", isFocused)
		isFocused = m.rightCursor == display && m.entryCursor == 1
		deleteBtn := RenderFocused(ButtonStyle, "DELETE", isFocused)
		displayContent = lipgloss.JoinVertical(lipgloss.Right, date, editBtn, deleteBtn, position)
		content := entryContentStyle.Width(m.width - (lipgloss.Width(displayContent) + 37)).Render(currEntry.content)
		displayContent = lipgloss.JoinHorizontal(lipgloss.Top, content, displayContent)
		leftArrow := arrowStyle.Render(lipgloss.PlaceVertical(lipgloss.Height(displayContent), lipgloss.Center, "<"))
		rightArrow := arrowStyle.Render(lipgloss.PlaceVertical(lipgloss.Height(displayContent), lipgloss.Center, ">"))
		displayContent = lipgloss.JoinHorizontal(lipgloss.Center, leftArrow, displayContent, rightArrow)
	} else {
		displayContent = lipgloss.PlaceHorizontal(m.width-31, lipgloss.Center, "NO "+tabsArr[m.tabCursor])
		displayContent = lipgloss.PlaceVertical(m.height-4, lipgloss.Center, displayContent)
	}
	isFocused = m.mainCursor > work && m.rightCursor == display
	displayContent = RenderFocused(displayStyle, displayContent, isFocused)

	rightSide := lipgloss.JoinVertical(lipgloss.Left, headerContent, displayContent)

	s = lipgloss.JoinHorizontal(lipgloss.Top, s, rightSide)

	v = tea.NewView(s)
	v.Cursor = c
	v.AltScreen = true
	return v
}
