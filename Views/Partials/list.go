package partials

import (
	"database/sql"

	"slices"
	"sort"
	"strings"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	database "github.com/thomasmckinstry/ouevre/db"
	"github.com/thomasmckinstry/ouevre/models"
	. "github.com/thomasmckinstry/ouevre/utils"
)

var db *sql.DB

type listKeyMap struct {
	Nav     key.Binding
	Focus   key.Binding
	Confirm key.Binding
}

type SortMsg int

var defaultListMap = listKeyMap{
	Nav: key.NewBinding(key.WithKeys("ctrl+h", "ctrl+l"),
		key.WithHelp("ctrl+h/l", "Navigate in/out of the list")),
	Focus:   key.NewBinding(key.WithKeys("esc")),
	Confirm: key.NewBinding(key.WithKeys("enter")),
}

type ListModel struct {
	table table.Model
	rows  []table.Row
}

func (m *ListModel) refreshList() {
	var works []models.Work
	client := database.GetClient()

	works = client.GetWorks()

	var rows []table.Row
	for _, row := range works {
		rows = append(rows, table.Row{row.Title, row.Tags, row.Medium, Status_itos(row.IntStatus), row.Year, row.Id})
	}

	m.table.SetRows(rows)
	m.rows = rows
}

func InitialList(width int, height int) ListModel {
	var columns = []table.Column{
		{Title: "Title", Width: width / 4},
		{Title: "Tags", Width: width / 3},
		{Title: "Medium", Width: width / 8},
		{Title: "Status", Width: width / 8},
		{Title: "Released", Width: width / 6},
		{Title: "Id", Width: 0},
	}

	t := table.New(
		table.WithColumns(columns),
		table.WithFocused(true),
		table.WithHeight(height-2),
		table.WithWidth(width),
	)
	t.Blur()

	s := table.DefaultStyles()
	s.Header = s.Header.
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(Unfocused).
		BorderBottom(true).
		Bold(false)
	s.Selected = s.Selected.
		Foreground(lipgloss.Color("#FFFFFF")).
		Background(Focused).
		Bold(false)
	t.SetStyles(s)

	model := ListModel{
		table: t,
	}

	model.refreshList()

	return model
}

func (m ListModel) Init() tea.Cmd {
	return nil
}

func (m *ListModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case models.DeleteWorkMsg, models.NewWorkMsg:
		m.refreshList()
	case tea.WindowSizeMsg:
		width := msg.Width - 21
		m.table.SetWidth(width)
		m.table.SetHeight(msg.Height - 2)
		m.table.SetColumns([]table.Column{
			{Title: "Title", Width: width / 4},
			{Title: "Tags", Width: width / 3},
			{Title: "Medium", Width: width / 8},
			{Title: "Status", Width: width / 8},
			{Title: "Released", Width: width / 6},
			{Title: "Id", Width: 0},
		})
		m.table.Update(msg)
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, defaultListMap.Focus):
			if m.table.Focused() {
				m.table.Blur()
			} else {
				m.table.Focus()
			}
		case key.Matches(msg, defaultListMap.Nav):
			if m.table.Focused() {
				m.table.Blur()
			} else {
				m.table.Focus()
			}
		case key.Matches(msg, defaultListMap.Confirm):
			currWork := models.WorkDetails(m.table.SelectedRow())
			if len(currWork) > 0 {
				cmd = func() tea.Msg { return models.ViewMsg(2) }
				cmd = tea.Batch(cmd, func() tea.Msg { return models.WorkDetails(m.table.SelectedRow()) })
			}
		default:
			m.table, cmd = m.table.Update(msg)
		}
	case SortMsg:
		rows := m.table.Rows()
		sort.Slice(rows, func(i, j int) bool {
			return rows[i][int(msg)] < rows[j][int(msg)]
		})
		m.table.SetRows(rows)
	case FilterMsg:
		var rows []table.Row
		filter := [][]string(msg)
		for _, row := range m.rows {
			include := true
			if !(strings.Contains(row[Title], filter[Title][0]) || strings.Contains(filter[Title][0], row[Title])) && filter[Title][0] != "" {
				continue
			} else if len(filter[Status]) > 0 && row[Status] != filter[Status][0] {
				continue
			}
			tags := strings.Split(row[Tags], ", ")
			for _, tag := range filter[Tags] {
				if !slices.Contains(tags, tag) {
					include = false
					break
				}
			}
			if !include {
				continue
			}
			mediums := strings.Split(row[Medium], ", ")
			for _, medium := range filter[Medium] {
				if !slices.Contains(mediums, medium) {
					include = false
					break
				}
			}
			if !include {
				continue
			}
			if include {
				rows = append(rows, row)
			}
		}
		m.table.SetRows(rows)
	}
	return m, cmd
}

func (m ListModel) View() tea.View {
	return tea.NewView(m.table.View())
}
