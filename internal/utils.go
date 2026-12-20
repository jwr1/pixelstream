package internal

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func NormalizeHost(rawURL string) (string, error) {
	if !strings.Contains(rawURL, "://") {
		rawURL = "http://" + rawURL
	}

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

type DetectScreenSizeOutput struct {
	Width  int `json:"width"`
	Height int `json:"height"`
}

func DetectScreenSize(host string) (DetectScreenSizeOutput, error) {

	resp, err := http.Get(host + "/api/v1/display/screen")
	if err != nil {
		return DetectScreenSizeOutput{}, err
	}

	defer resp.Body.Close()

	// 5. Decode the JSON stream directly into the struct
	var out DetectScreenSizeOutput
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return DetectScreenSizeOutput{}, err
	}

	return out, nil
}
