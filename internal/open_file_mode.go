package internal

import (
	"pixelstream/charmbracelet/bubbles/filepicker"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	zone "github.com/lrstanley/bubblezone"
)

func NewOpenFileMode(initDir string) OpenFileMode {
	fp := filepicker.New()
	fp.CurrentDirectory = initDir
	fp.ShowPermissions = false
	fp.AllowedTypes = ffmpegSupportedExtensions

	return OpenFileMode{
		filepicker: fp,
	}
}

type OpenFileMode struct {
	filepicker filepicker.Model
}

func (m OpenFileMode) Init() tea.Cmd {
	return m.filepicker.Init()
}

func (m OpenFileMode) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit

		case "q":
			return NewMenuMode(), nil
		}
	}

	var cmd tea.Cmd
	m.filepicker, cmd = m.filepicker.Update(msg)

	if didSelect, path := m.filepicker.DidSelectFile(msg); didSelect {
		return SwitchMode(NewPlayMode(path))
	}

	return m, cmd
}

func (m OpenFileMode) View() string {
	var s strings.Builder
	s.WriteString("\n  ")
	s.WriteString(m.filepicker.Styles.Directory.Render(m.filepicker.CurrentDirectory))
	s.WriteString("\n\n")
	s.WriteString(m.filepicker.View())
	s.WriteString("\n")
	return zone.Scan(s.String())
}

var ffmpegSupportedExtensions = []string{".264", ".265", ".266", ".302", ".3g2", ".3gp", ".669", ".722", ".aa", ".aa3", ".aac", ".aax", ".abc", ".ac3", ".ac4", ".acm", ".adf", ".adp", ".ads", ".adx", ".aea", ".afc", ".aix", ".al", ".amf", ".ams", ".ans", ".apc", ".ape", ".apl", ".aptx", ".aptxhd", ".aqt", ".art", ".asc", ".ast", ".avc", ".avi", ".avif", ".avr", ".avs", ".avs2", ".avs3", ".bcstm", ".bfstm", ".binka", ".bit", ".bitpacked", ".bmv", ".bonk", ".brstm", ".c2", ".cdata", ".cdg", ".cdxl", ".cgi", ".cif", ".dat", ".daud", ".dav", ".dbm", ".dfpwm", ".dif", ".digi", ".diz", ".dmf", ".dsm", ".dss", ".dtk", ".dtm", ".dts", ".dtshd", ".dv", ".eac3", ".ec3", ".evc", ".f4v", ".fap", ".far", ".flac", ".flm", ".flv", ".fsb", ".fwse", ".g722", ".g723_1", ".g729", ".gdm", ".genh", ".gif", ".gsm", ".h261", ".h264", ".h265", ".h266", ".h26l", ".hca", ".heic", ".heif", ".hevc", ".iamf", ".ice", ".idf", ".idx", ".ifv", ".imf", ".imx", ".ipu", ".ircam", ".ism", ".isma", ".ismv", ".it", ".itgz", ".itr", ".itz", ".ivr", ".j2b", ".j2k", ".jxl", ".kux", ".laf", ".lvf", ".m15", ".m2a", ".m4a", ".m4b", ".m4v", ".mac", ".mca", ".mcc", ".mdgz", ".mdl", ".mdr", ".mdz", ".med", ".mid", ".mj2", ".mjpeg", ".mjpg", ".mk3d", ".mka", ".mks", ".mkv", ".mlp", ".mmcmp", ".mms", ".mo3", ".mod", ".mods", ".moflex", ".mov", ".mp2", ".mp3", ".mp4", ".mpa", ".mpc", ".mpl2", ".mpo", ".mptm", ".msbc", ".msf", ".mt2", ".mtaf", ".mtm", ".musx", ".mvi", ".mxg", ".nfo", ".nist", ".nsp", ".nst", ".nut", ".obu", ".ogg", ".okt", ".oma", ".omg", ".osq", ".paf", ".pdv", ".pjs", ".plm", ".ppm", ".psm", ".psp", ".pt36", ".ptm", ".pvf", ".qcif", ".qoa", ".rco", ".rcv", ".rgb", ".rka", ".rsd", ".rso", ".rt", ".s3gz", ".s3m", ".s3r", ".s3z", ".sami", ".sb", ".sbc", ".sbg", ".scc", ".sdns", ".sdr2", ".sds", ".sdx", ".ser", ".sf", ".sfx", ".sfx2", ".sga", ".shn", ".sln", ".smi", ".son", ".sph", ".ss2", ".st26", ".stk", ".stl", ".stm", ".stp", ".str", ".sub", ".sup", ".svag", ".svs", ".sw", ".tak", ".tco", ".thd", ".tta", ".ty", ".ty+", ".ub", ".ul", ".ult", ".umx", ".usm", ".uw", ".v", ".v210", ".vag", ".vb", ".vc1", ".viv", ".vpk", ".vqe", ".vqf", ".vql", ".vt", ".vtt", ".vvc", ".wa", ".way", ".webm", ".wow", ".wsd", ".xl", ".xm", ".xmd", ".xmgz", ".xmr", ".xmv", ".xmz", ".xpk", ".xvag", ".y4m", ".yop", ".yuv", ".yuv10"}
