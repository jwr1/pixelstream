package internal

import (
	"errors"
	"fmt"
	"net/url"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func GetUrlHost(rawURL string) (string, error) {
	newURL, err := url.ParseRequestURI(rawURL)
	if err != nil {
		return "", err
	}

	if newURL.OmitHost {
		return "", errors.New("missing or invalid host")
	}

	return newURL.Scheme + "://" + newURL.Host, nil
}

func SwitchMode(mode tea.Model) (tea.Model, tea.Cmd) {
	return mode, tea.Batch(
		mode.Init(),
		tea.WindowSize(),
	)
}

var helpStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#626262")).Render

func FmtDuration(d time.Duration) string {
	d = d.Round(time.Second)
	h := d / time.Hour
	d -= h * time.Hour
	m := d / time.Minute
	d -= m * time.Minute
	s := d / time.Second
	return fmt.Sprintf("%02d:%02d:%02d", h, m, s)
}
