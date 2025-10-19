// main.go
package main

import (
	"fmt"
	"os"
	"strconv"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type model struct {
	startTime   time.Time
	total       time.Duration
	elapsed     time.Duration
	percentDone float64
	done        bool
}

type tickMsg time.Time

func (m model) Init() tea.Cmd {
	// We don't need to store the ticker in the model since bubbletea handles the timing
	return tea.Every(time.Second, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	case tickMsg:
		if m.done {
			return m, nil
		}
		m.elapsed = time.Since(m.startTime)
		m.percentDone = m.elapsed.Seconds() / m.total.Seconds()
		if m.elapsed >= m.total {
			m.done = true
			m.percentDone = 1
		}
		return m, tea.Every(time.Second, func(t time.Time) tea.Msg {
			return tickMsg(t)
		})
	}
	return m, nil
}

func (m model) View() string {
	barWidth := 30
	progress := int(m.percentDone * float64(barWidth))
	bar := lipgloss.NewStyle().Foreground(lipgloss.Color("#A277FF")).Render("█")
	empty := lipgloss.NewStyle().Foreground(lipgloss.Color("#3C3C3C")).Render("░")

	barStr := ""
	for i := 0; i < barWidth; i++ {
		if i < progress {
			barStr += bar
		} else {
			barStr += empty
		}
	}

	minutes := int(m.elapsed.Minutes())
	seconds := int(m.elapsed.Seconds()) % 60

	return fmt.Sprintf(
		"\n> ma7rath\n\nStarted at: %s  -  %dm%ds\n\n%s  %.0f%%\n\nPress 'q' to exit\n",
		m.startTime.Format("3:04PM"),
		minutes, seconds,
		barStr, m.percentDone*100,
	)
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: ma7rath <minutes>")
		os.Exit(1)
	}

	minutes, err := strconv.Atoi(os.Args[1])
	if err != nil || minutes <= 0 {
		fmt.Println("Please provide a valid number of minutes.")
		os.Exit(1)
	}

	duration := time.Duration(minutes) * time.Minute
	p := tea.NewProgram(model{
		startTime: time.Now(),
		total:     duration,
	})

	if _, err := p.Run(); err != nil {
		fmt.Println("Error running program:", err)
		os.Exit(1)
	}
}
