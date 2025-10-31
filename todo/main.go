package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// --- CONFIG & STYLES ---

var (
	appStyle     = lipgloss.NewStyle().Padding(1, 2)
	titleStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("#FFF7DB")).Background(lipgloss.Color("#5C5C5C")).Padding(0, 1)
	formStyle    = lipgloss.NewStyle().Border(lipgloss.NormalBorder(), true).Padding(1)
	errorStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF0000"))
	statusStyle  = lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "#43BF6D", Dark: "#73F59F"})
	pendingStyle = lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "#9B9B9B", Dark: "#5C5C5C"})
)

const (
	taskFile = "task.txt"

	// View states
	viewList viewState = iota
	viewNew
)

// --- DATA MODEL (FROM YOUR CODE) ---

type Todo struct {
	TaskNum  int
	TaskName string
	Priority int
	Desc     string
	Status   bool
}

// --- BUBBLE TEA ITEM & DELEGATE ---

// item implements list.Item
type item struct {
	todo Todo
}

func (i item) Title() string {
	var status string
	if i.todo.Status {
		status = statusStyle.Render("[✅]")
	} else {
		status = pendingStyle.Render("[ ]")
	}
	return fmt.Sprintf("%s %s", status, i.todo.TaskName)
}

func (i item) Description() string {
	priorityStr := fmt.Sprintf("Priority: %d", i.todo.Priority)
	// Apply color based on priority
	switch i.todo.Priority {
	case 1:
		priorityStr = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF4136")).Render(priorityStr) // Red
	case 2:
		priorityStr = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF851B")).Render(priorityStr) // Orange
	case 3:
		priorityStr = lipgloss.NewStyle().Foreground(lipgloss.Color("#FFDC00")).Render(priorityStr) // Yellow
		// 4 and 5 can be default
	}

	return fmt.Sprintf("%s | %s", priorityStr, i.todo.Desc)
}
func (i item) FilterValue() string { return i.todo.TaskName }

// itemDelegate implements list.ItemDelegate
type itemDelegate struct{}

func (d itemDelegate) Height() int                               { return 2 }
func (d itemDelegate) Spacing() int                              { return 1 }
func (d itemDelegate) Update(msg tea.Msg, m *list.Model) tea.Cmd { return nil }
func (d itemDelegate) Render(w io.Writer, m list.Model, index int, listItem list.Item) {
	i, ok := listItem.(item)
	if !ok {
		return
	}

	str := i.Title() + "\n" + i.Description()
	style := lipgloss.NewStyle().Padding(0, 0, 0, 2)

	if index == m.Index() {
		// Style for the selected item
		style = style.Foreground(lipgloss.Color("#61DAFB")).Border(lipgloss.NormalBorder(), false, false, false, true).BorderForeground(lipgloss.Color("#61DAFB")).Padding(0, 0, 0, 1)
	}

	fmt.Fprint(w, style.Render(str))
}

// --- MAIN BUBBLE TEA MODEL ---

type viewState int

type Model struct {
	list     list.Model        // The list of tasks
	inputs   []textinput.Model // Form inputs for a new task
	allTasks []Todo            // Source of truth for tasks
	keys     keyMap            // Keybindings
	help     help.Model        // Help view
	state    viewState         // Current view (list or new task form)
	width    int               // Terminal width
	height   int               // Terminal height
	err      error             // For error messages
}

// --- KEYBINDINGS ---

type keyMap struct {
	New        key.Binding
	Toggle     key.Binding
	Delete     key.Binding
	Quit       key.Binding
	Confirm    key.Binding
	Back       key.Binding
	CycleFocus key.Binding
}

var defaultKeys = keyMap{
	New: key.NewBinding(
		key.WithKeys("n"),
		key.WithHelp("n", "new task"),
	),
	Toggle: key.NewBinding(
		key.WithKeys("enter", " "),
		key.WithHelp("enter/space", "toggle complete"),
	),
	Delete: key.NewBinding(
		key.WithKeys("d", "backspace"),
		key.WithHelp("d/bksp", "delete"),
	),
	Quit: key.NewBinding(
		key.WithKeys("q", "ctrl+c"),
		key.WithHelp("q/ctrl+c", "quit"),
	),
	Confirm: key.NewBinding(
		key.WithKeys("enter"),
		key.WithHelp("enter", "confirm"),
	),
	Back: key.NewBinding(
		key.WithKeys("esc"),
		key.WithHelp("esc", "back to list"),
	),
	CycleFocus: key.NewBinding(
		key.WithKeys("tab"),
		key.WithHelp("tab", "next field"),
	),
}

func (k keyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.New, k.Toggle, k.Delete, k.Quit}
}

func (k keyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{k.New, k.Toggle, k.Delete, k.Quit},
	}
}

func (k keyMap) FormKeys() []key.Binding {
	return []key.Binding{k.Confirm, k.Back, k.CycleFocus}
}

func newInputs() []textinput.Model {
	inputs := make([]textinput.Model, 3)

	inputs[0] = textinput.New()
	inputs[0].Placeholder = "Task Name"
	inputs[0].Focus()
	inputs[0].CharLimit = 100
	inputs[0].Width = 50

	inputs[1] = textinput.New()
	inputs[1].Placeholder = "Priority (1-5)"
	inputs[1].CharLimit = 1
	inputs[1].Width = 20
	inputs[1].Validate = func(s string) error {
		if s == "" {
			return nil
		}
		p, err := strconv.Atoi(s)
		if err != nil {
			return fmt.Errorf("must be a number")
		}
		if p < 1 || p > 5 {
			return fmt.Errorf("must be between 1 and 5")
		}
		return nil
	}

	inputs[2] = textinput.New()
	inputs[2].Placeholder = "Description"
	inputs[2].CharLimit = 200
	inputs[2].Width = 50

	return inputs
}

func initialModel() Model {
	l := list.New([]list.Item{}, itemDelegate{}, 0, 0)
	l.Title = "My Todo List"
	l.SetShowStatusBar(false)
	l.SetShowPagination(true)
	l.Styles.Title = titleStyle

	h := help.New()
	h.ShowAll = false

	return Model{
		list:     l,
		inputs:   newInputs(),
		allTasks: []Todo{},
		keys:     defaultKeys,
		help:     h,
		state:    viewList,
	}
}

type tasksLoadedMsg struct{ tasks []Todo }
type taskSavedMsg struct{}
type errorMsg struct{ err error }

func (e errorMsg) Error() string { return e.err.Error() }

func loadTasksCmd() tea.Cmd {
	return func() tea.Msg {
		data, err := os.ReadFile(taskFile)
		if err != nil {
			if os.IsNotExist(err) {
				return tasksLoadedMsg{tasks: []Todo{}}
			}
			return errorMsg{err}
		}

		lines := strings.Split(string(data), "\n")
		tasks := []Todo{}

		for _, line := range lines {
			if strings.TrimSpace(line) == "" {
				continue
			}
			task, err := parseTask(line)
			if err != nil {
				return errorMsg{err}
			}
			tasks = append(tasks, task)
		}
		return tasksLoadedMsg{tasks: tasks}
	}
}

func saveTasksCmd(tasks []Todo) tea.Cmd {
	return func() tea.Msg {
		var content strings.Builder
		for _, task := range tasks {
			line := fmt.Sprintf("TaskNum:%d|TaskName:%s|Priority:%d|Desc:%s|Status:%v\n",
				task.TaskNum, task.TaskName, task.Priority, task.Desc, task.Status)
			content.WriteString(line)
		}

		err := os.WriteFile(taskFile, []byte(content.String()), 0644)
		if err != nil {
			return errorMsg{err}
		}
		return taskSavedMsg{}
	}
}

func parseTask(line string) (Todo, error) {
	task := Todo{}
	parts := strings.Split(line, "|")
	if len(parts) != 5 {
		return task, fmt.Errorf("invalid task format: %s", line)
	}

	for _, part := range parts {
		kv := strings.SplitN(part, ":", 2)
		if len(kv) != 2 {
			return task, fmt.Errorf("invalid field format: %s", part)
		}
		key, value := kv[0], kv[1]

		switch key {
		case "TaskNum":
			task.TaskNum, _ = strconv.Atoi(value)
		case "TaskName":
			task.TaskName = value
		case "Priority":
			task.Priority, _ = strconv.Atoi(value)
		case "Desc":
			task.Desc = value
		case "Status":
			task.Status, _ = strconv.ParseBool(value)
		}
	}
	return task, nil
}

func getNextID(tasks []Todo) int {
	maxID := 0
	for _, task := range tasks {
		if task.TaskNum > maxID {
			maxID = task.TaskNum
		}
	}
	return maxID + 1
}

func convertTodosToItems(tasks []Todo) []list.Item {
	items := make([]list.Item, len(tasks))
	for i, task := range tasks {
		items[i] = item{todo: task}
	}
	return items
}

func (m Model) Init() tea.Cmd {
	return loadTasksCmd()
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.help.Width = msg.Width
		h, v := appStyle.GetFrameSize()
		m.list.SetSize(msg.Width-h, msg.Height-v-1)

	case tasksLoadedMsg:
		m.allTasks = msg.tasks
		m.list.SetItems(convertTodosToItems(m.allTasks))

	case taskSavedMsg:
		return m, nil

	case errorMsg:
		m.err = msg.err
		return m, nil

	case tea.KeyMsg:
		if m.err != nil {
			m.err = nil
			return m, nil
		}

		switch m.state {
		case viewList:
			cmd = m.updateListView(msg)
		case viewNew:
			cmd = m.updateNewView(msg)
		}
		cmds = append(cmds, cmd)

	default:
		if m.state == viewNew {
			cmd = m.updateInputs(msg)
			cmds = append(cmds, cmd)
		}
	}

	return m, tea.Batch(cmds...)
}

func (m *Model) updateListView(msg tea.KeyMsg) tea.Cmd {
	var cmd tea.Cmd

	switch {
	case key.Matches(msg, m.keys.New):
		m.state = viewNew
		m.inputs[0].Focus()
		m.help.ShowAll = true
		return nil

	case key.Matches(msg, m.keys.Toggle):
		i, ok := m.list.SelectedItem().(item)
		if ok {
			for idx, task := range m.allTasks {
				if task.TaskNum == i.todo.TaskNum {
					m.allTasks[idx].Status = !m.allTasks[idx].Status
					break
				}
			}
			m.list.SetItems(convertTodosToItems(m.allTasks))
			return saveTasksCmd(m.allTasks)
		}

	case key.Matches(msg, m.keys.Delete):
		selected, ok := m.list.SelectedItem().(item)
		if ok {
			newTasks := []Todo{}
			for _, task := range m.allTasks {
				if task.TaskNum != selected.todo.TaskNum {
					newTasks = append(newTasks, task)
				}
			}
			m.allTasks = newTasks
			m.list.SetItems(convertTodosToItems(m.allTasks))
			m.list.RemoveItem(m.list.Index())
			return saveTasksCmd(m.allTasks)
		}

	case key.Matches(msg, m.keys.Quit):
		return tea.Quit
	}

	m.list, cmd = m.list.Update(msg)
	return cmd
}

func (m *Model) updateNewView(msg tea.KeyMsg) tea.Cmd {
	switch {
	case key.Matches(msg, m.keys.Back):
		m.state = viewList
		m.help.ShowAll = false
		m.resetForm()
		return nil

	case key.Matches(msg, m.keys.CycleFocus):
		focused := -1
		for i := range m.inputs {
			if m.inputs[i].Focused() {
				focused = i
				break
			}
		}

		if focused != -1 {
			m.inputs[focused].Blur()
			next := (focused + 1) % len(m.inputs)
			m.inputs[next].Focus()
		} else {
			m.inputs[0].Focus()
		}
		return nil

	case key.Matches(msg, m.keys.Confirm):

		taskName := m.inputs[0].Value()
		priorityStr := m.inputs[1].Value()
		isValidPriority := m.inputs[1].Validate(priorityStr) == nil

		if taskName != "" && priorityStr != "" && isValidPriority {
			priority, _ := strconv.Atoi(priorityStr)

			newTask := Todo{
				TaskNum:  getNextID(m.allTasks),
				TaskName: taskName,
				Priority: priority,
				Desc:     m.inputs[2].Value(),
				Status:   false,
			}

			m.allTasks = append(m.allTasks, newTask)
			m.list.SetItems(convertTodosToItems(m.allTasks))

			m.state = viewList
			m.help.ShowAll = false
			m.resetForm()
			return saveTasksCmd(m.allTasks)
		}
	}

	return m.updateInputs(msg)
}

func (m *Model) updateInputs(msg tea.Msg) tea.Cmd {
	var cmds = make([]tea.Cmd, len(m.inputs))
	for i := range m.inputs {
		m.inputs[i], cmds[i] = m.inputs[i].Update(msg)
	}
	return tea.Batch(cmds...)
}

func (m *Model) resetForm() {
	for i := range m.inputs {
		m.inputs[i].Reset()
		m.inputs[i].Blur()
	}
}

func (m Model) View() string {
	if m.err != nil {
		errorView := errorStyle.Render("Error: " + m.err.Error() + "\n\nPress any key to dismiss.")
		return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, errorView)
	}

	var mainView string

	if m.state == viewNew {
		var b strings.Builder
		b.WriteString(titleStyle.Render(" ✨ New Task ") + "\n\n")
		for i := range m.inputs {
			b.WriteString(m.inputs[i].View())
			if m.inputs[i].Err != nil {
				b.WriteString(" " + errorStyle.Render(m.inputs[i].Err.Error()))
			}
			b.WriteString("\n")
		}

		form := formStyle.Render(b.String())
		mainView = lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, form)
	} else {
		mainView = m.list.View()
	}

	var helpView string

	if m.state == viewNew {
		helpView = m.help.View(m.keys)
	} else {
		helpView = m.help.View(m.keys)
	}

	return appStyle.Render(lipgloss.JoinVertical(lipgloss.Top, mainView, helpView))
}

func main() {
	m := initialModel()
	p := tea.NewProgram(m, tea.WithAltScreen())

	if _, err := p.Run(); err != nil {
		fmt.Println("Error running program:", err)
		os.Exit(1)
	}
}
