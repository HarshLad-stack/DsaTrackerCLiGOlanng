package main

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
)

type Problem struct {
	Name        string
	Language    string
	Code        string
	Status      string
	CreatedAt   string
	CompletedAt string
	
}

type model struct {
	problems []Problem
	cursor   int
	mode     string
	input    string
	temp     Problem 
}

func initialModel() model {
	return model{
		problems: loadProblems(),
		mode:     "list",
	}
}

func (m model) Init() tea.Cmd {
	return nil
}
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.KeyMsg:

		switch msg.String() {

		case "q", "ctrl+c":
			return m, tea.Quit

		case "a":
			m.mode = "add-name"
			m.input = ""

		case "enter":
			switch m.mode{
			case "add-name":
				m.temp.Name=m.input
				m.input=""
				m.mode="add-language	"
			}
			
		case "add-language":
			m.temp.Language = m.input
			m.input = ""
			m.mode = "add-code"
		case "add-code":
			m.temp.Code = m.input
			m.temp.Status = "Not Started"
			m.temp.CreatedAt = "2026-01-17"
			m.temp.CompletedAt = ""

		
			m.problems=append(m.problems, m.temp)
			saveProblem(m.problems)
			m.mode="list"
			m.input=""

			}

		case "backspace":
			if len(m.input) > 0 {
				m.input = m.input[:len(m.input)-1]
			}

		default:
			if m.mode == "add-name"||m.mode=="Add-language"||m.mode=="add-code" {
				m.input += msg.String()
			}
		}

	}

	return m, nil
}

func (m model) View() string {
	switch m.mode {
	case "list":
		return fmt.Sprintf("Press A to add a new problem\nPress Q to quit\n\nSaved Problems: %d\n", len(m.problems))

	case "add-name":
		return "Enter Problem Name:\n" + m.input

	case "add-language":
		return "Enter Language:\n" + m.input

	case "add-code":
		return "Enter Code (finish with Enter):\n" + m.input

	default:
		return "Unknown mode"
	}
}


func main() {
	p := tea.NewProgram(initialModel())
	_, err := p.Run() // <- notice the `_` for the model
	if err != nil {
		fmt.Printf("Error running program: %v\n", err)
	}

}
