package internal

import (
	"fmt"
	"pixelstream/internal/av"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	zone "github.com/lrstanley/bubblezone"
)

var Host string

var buttonStyle = lipgloss.NewStyle().
	Foreground(lipgloss.Color("#FFF7DB")).
	Background(lipgloss.Color("#F25D94")).
	Padding(0, 3).
	MarginTop(1).
	MarginRight(2)

type PlayMode struct {
	width  int
	height int

	input         string
	frame         *Frame
	fps           int
	keymap        PlayModeKeymap
	help          help.Model
	progress      progress.Model
	readFrameLock *CmdLock
	sendFrameLock *CmdLock
	media         *av.Media
	err           error

	playing bool

	isSeeking *bool
	seekValue *time.Duration

	// Solely used for synchronizing media frames with system clock
	startTimeSync *time.Time
}

type PlayModeKeymap struct {
	start         key.Binding
	stop          key.Binding
	quit          key.Binding
	skipBackwards key.Binding
	skipForwards  key.Binding
}

func NewPlayMode(input string) PlayMode {
	screenSize, err := DetectScreenSize(Host)
	if err != nil {
		panic(err)
	}

	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))

	m := PlayMode{
		input: input,
		frame: &Frame{
			width:  screenSize.Width,
			height: screenSize.Height,
			data:   make([][3]uint8, screenSize.Width*screenSize.Height),
		},
		keymap: PlayModeKeymap{
			start: key.NewBinding(
				key.WithKeys(" ", "k"),
				key.WithHelp("space/k", "start"),
			),
			stop: key.NewBinding(
				key.WithKeys(" ", "k"),
				key.WithHelp("space/k", "stop"),
			),
			quit: key.NewBinding(
				key.WithKeys("ctrl+c", "q"),
				key.WithHelp("q", "quit"),
			),
			skipBackwards: key.NewBinding(
				key.WithKeys("left", "j"),
				key.WithHelp("←/j", "backwards"),
			),
			skipForwards: key.NewBinding(
				key.WithKeys("right", "l"),
				key.WithHelp("→/l", "forwards"),
			),
		},
		help:          help.New(),
		progress:      progress.New(progress.WithoutPercentage(), progress.WithWidth(46), progress.WithScaledGradient("#FF7CCB", "#FDFF8C")),
		readFrameLock: &CmdLock{},
		sendFrameLock: &CmdLock{},

		playing:       true,
		isSeeking:     new(bool),
		seekValue:     new(time.Duration),
		startTimeSync: new(time.Time),
	}

	m.keymap.start.SetEnabled(false)

	return m
}

func (m PlayMode) Init() tea.Cmd {
	return m.openMedia
}

func (m PlayMode) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Sequence(m.closeMedia, tea.Quit)

		case "q":
			return NewMenuMode(), m.closeMedia
		}

		switch {
		case key.Matches(msg, m.keymap.start, m.keymap.stop):
			m.playing = !m.playing

			m.keymap.stop.SetEnabled(m.playing)
			m.keymap.start.SetEnabled(!m.playing)

			if m.playing {
				m.resyncMedia()
				return m, m.readFrameLock.TryLock(m.readFrame)
			} else {
				return m, nil
			}

		case key.Matches(msg, m.keymap.skipBackwards):
			m.seekAdd(-10 * time.Second)
			return m, m.readFrameLock.TryLock(m.readFrame)

		case key.Matches(msg, m.keymap.skipForwards):
			m.seekAdd(+10 * time.Second)
			return m, m.readFrameLock.TryLock(m.readFrame)
		}

	case openMediaMsg:
		m.media = msg.media

		m.resyncMedia()
		return m, m.readFrameLock.TryLock(m.readFrame)

	case fpsMsg:
		m.fps = msg.FPS

		return m, nil

	case readFrameMsg:
		if msg.frame != nil {
			m.frame = msg.frame

			if m.media.IsEOF() {
				m.playing = false
				m.keymap.stop.SetEnabled(m.playing)
				m.keymap.start.SetEnabled(!m.playing)
			}
		}

		if msg.err != nil {
			m.err = msg.err
		}

		if m.playing {
			return m, tea.Batch(m.readFrameLock.TryLock(m.readFrame), m.sendFrameLock.TryLock(func() tea.Msg {
				start := time.Now()
				m.frame.SendFrame(Host + "/api/v1/notifications")
				elapsed := time.Since(start)
				return fpsMsg{
					FPS: 1000 / int(elapsed.Milliseconds()),
				}
			}))
		} else {
			return m, nil
		}

	case tea.MouseMsg:
		if msg.Button != tea.MouseButtonLeft {
			return m, nil
		}

		if zone.Get("progress").InBounds(msg) {
			xPos, _ := zone.Get("progress").Pos(msg)
			width := zone.Get("progress").EndX - zone.Get("progress").StartX

			seek := time.Duration(float64(m.media.Duration()) * (float64(xPos) / float64(width)))
			m.seekSet(seek)

			return m, m.readFrameLock.TryLock(m.readFrame)
		}

		if msg.Action != tea.MouseActionRelease {
			return m, nil
		}

		if zone.Get("play").InBounds(msg) {
			m.playing = !m.playing

			m.keymap.stop.SetEnabled(m.playing)
			m.keymap.start.SetEnabled(!m.playing)

			if m.playing {
				m.resyncMedia()
				return m, m.readFrameLock.TryLock(m.readFrame)
			} else {
				return m, nil
			}
		}

		return m, nil

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

		return m, nil
	}

	return m, nil
}

func (m PlayMode) View() string {
	if m.width == 0 || m.height == 0 {
		return ""
	}

	var s strings.Builder

	if m.err != nil {
		s.WriteString(m.err.Error())
		s.WriteRune('\n')
	}

	if m.media != nil {
		s.WriteString(m.frame.View())
		s.WriteRune('\n')

		var elapsed time.Duration
		if *m.isSeeking {
			elapsed = *m.seekValue
		} else {
			elapsed = m.media.Elapsed()
		}

		s.WriteString(FmtDuration(elapsed))
		s.WriteRune(' ')
		m.progress.Width = m.width - 18
		s.WriteString(zone.Mark("progress", m.progress.ViewAs(float64(elapsed)/float64(m.media.Duration()))))
		s.WriteRune(' ')
		s.WriteString(FmtDuration(m.media.Duration()))

		s.WriteRune('\n')

		fmt.Fprint(&s, m.fps, " FPS ")

		if m.playing {
			s.WriteString(zone.Mark("play", buttonStyle.Render("⏸ Pause")))
		} else {
			s.WriteString(zone.Mark("play", buttonStyle.Render("⏵ Play ")))
		}

		s.WriteString(m.helpView())

		// s.WriteString(fmt.Sprintln("EOF:", m.media.IsEOF()))
	}

	return zone.Scan(s.String())
}

func (m PlayMode) helpView() string {
	return "\n" + m.help.ShortHelpView([]key.Binding{
		m.keymap.start,
		m.keymap.stop,
		m.keymap.quit,
		m.keymap.skipBackwards,
		m.keymap.skipForwards,
	})
}

type openMediaMsg struct {
	media *av.Media
	err   error
}

type readFrameMsg struct {
	frame *Frame
	err   error
}

type fpsMsg struct {
	FPS int
}

func (m PlayMode) openMedia() tea.Msg {
	media, err := av.Open(m.input, m.frame.width, m.frame.height)

	return openMediaMsg{media, err}
}

func (m PlayMode) closeMedia() tea.Msg {
	m.media.Close()

	return nil
}

func (m *PlayMode) readFrame() tea.Msg {
	if *m.isSeeking {
		for {
			seekValue := *m.seekValue
			if err := m.media.Seek(seekValue); err != nil {
				m.err = err
			}
			// Continue seeking if the seek value has changed.
			if seekValue == *m.seekValue {
				break
			}
		}

		*m.isSeeking = false
		m.resyncMedia()
	} else {
		err := m.media.DecodeFrame()
		if err != nil {
			return readFrameMsg{nil, err}
		}
	}

	image, err := m.media.ScaleAndOutputImage()
	if err != nil {
		return readFrameMsg{nil, err}
	}

	timeDiff := m.media.Elapsed() - time.Since(*m.startTimeSync)
	if timeDiff > 0 {
		time.Sleep(timeDiff)
	}

	for j := 0; j < len(image.Pix); j += 4 {
		m.frame.data[j/4] = [3]uint8{image.Pix[j], image.Pix[j+1], image.Pix[j+2]}
	}

	return readFrameMsg{m.frame, nil}
}

func (m *PlayMode) resyncMedia() {
	*m.startTimeSync = time.Now().Add(-m.media.Elapsed())
}

func (m *PlayMode) seekAdd(d time.Duration) {
	if !*m.isSeeking {
		*m.isSeeking = true
		*m.seekValue = m.media.Elapsed()
	}

	*m.seekValue += d

	if *m.seekValue < 0 {
		*m.seekValue = 0
	}
	if *m.seekValue > m.media.Duration() {
		*m.seekValue = m.media.Duration()
	}
}

func (m *PlayMode) seekSet(d time.Duration) {
	if !*m.isSeeking {
		*m.isSeeking = true
	}

	*m.seekValue = d

	if *m.seekValue < 0 {
		*m.seekValue = 0
	}
	if *m.seekValue > m.media.Duration() {
		*m.seekValue = m.media.Duration()
	}
}
