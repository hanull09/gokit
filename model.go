package main

import (
	"log"
	"os/exec"

	tea "github.com/charmbracelet/bubbletea"
)

const (
	listView uint = iota
)

type Model struct {
	state      uint
	listIndex  int
	gitHubUrls []*Temple
}

func NewModel(gitHubUrls []*Temple) *Model {
	return &Model{
		state:      listView,
		gitHubUrls: gitHubUrls,
	}
}

func (m *Model) Init() tea.Cmd {
	return nil
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		key := msg.String()
		switch m.state {
		case listView:
			switch key {
			case "q":
				return m, tea.Quit
			case "up", "k":
				if m.listIndex > 0 {
					m.listIndex--
				}
			case "down", "j":
				if m.listIndex < len(m.gitHubUrls)-1 {
					m.listIndex++
				}

			case "enter":
				err := exec.Command("git", "clone", m.gitHubUrls[m.listIndex].GitHubUrl).Run()
				if err != nil {
					log.Fatal(err)
					return m, tea.Quit
				}
			}

		}
	}
	return m, tea.Batch(cmds...)
}
