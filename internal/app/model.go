package app

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/jdefrancesco/tuifl/internal/audio/engine"
	"github.com/jdefrancesco/tuifl/internal/seq"
)

type Transport interface {
	Start()
	Stop()
	SetBPM(int)
	SetPattern(engine.Pattern)
	Playhead() int
}

type Model struct {
	eng Transport

	cursorT   int
	cursorS   int
	selectedT int

	bpm       int
	isPlaying bool
	statusMsg string

	pat engine.Pattern
}

func NewModel(eng Transport) Model {
	pat := engine.DefaultPattern(8, 16)

	m := Model{
		eng:       eng,
		cursorT:   0,
		cursorS:   0,
		selectedT: 0,
		bpm:       120,
		isPlaying: false,
		statusMsg: "Ready",
		pat:       pat,
	}
	m.eng.SetBPM(m.bpm)
	m.eng.SetPattern(m.pat)
	return m
}

func (m Model) Init() tea.Cmd { return nil }

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch v := msg.(type) {
	case tea.KeyMsg:
		k := v.String()

		switch k {
		case "ctrl+c", "q":
			return m, tea.Quit

		case " ":
			m.isPlaying = !m.isPlaying
			if m.isPlaying {
				m.statusMsg = "Playing"
				m.eng.Start()
			} else {
				m.statusMsg = "Stopped"
				m.eng.Stop()
			}

		case "left", "h":
			if m.cursorS > 0 {
				m.cursorS--
			}
		case "right", "l":
			if m.cursorS < m.pat.Steps-1 {
				m.cursorS++
			}
		case "up", "k":
			if m.cursorT > 0 {
				m.cursorT--
				m.selectedT = m.cursorT
			}
		case "down", "j":
			if m.cursorT < len(m.pat.Tracks)-1 {
				m.cursorT++
				m.selectedT = m.cursorT
			}

		case "enter", "x":
			seq.ToggleStep(&m.pat, m.cursorT, m.cursorS, 0.8)
			m.pushPattern()

		case "c":
			seq.ClearTrack(&m.pat, m.selectedT)
			m.pushPattern()

		case "C":
			seq.ClearAll(&m.pat)
			m.pushPattern()

		case "+", "=":
			if m.bpm < 300 {
				m.bpm++
				m.eng.SetBPM(m.bpm)
			}
		case "-", "_":
			if m.bpm > 30 {
				m.bpm--
				m.eng.SetBPM(m.bpm)
			}

		case "m":
			seq.ToggleMute(&m.pat, m.selectedT)
			m.pushPattern()

		case "]":
			seq.AdjustTrackVol(&m.pat, m.selectedT, +0.05)
			m.pushPattern()
		case "[":
			seq.AdjustTrackVol(&m.pat, m.selectedT, -0.05)
			m.pushPattern()

		case "i":
			m.pat.Tracks[m.selectedT].Inst = m.pat.Tracks[m.selectedT].Inst.Next()
			m.pushPattern()
		case "I":
			m.pat.Tracks[m.selectedT].Inst = m.pat.Tracks[m.selectedT].Inst.Prev()
			m.pushPattern()

		case "p":
			m.pat = PresetBasic(m.pat)
			m.statusMsg = "Preset loaded"
			m.pushPattern()

		default:
			// velocity keys: '1'..'9' => 0.1..0.9, '0' => 1.0
			if len(k) == 1 && k[0] >= '0' && k[0] <= '9' {
				var vel float64
				if k[0] == '0' {
					vel = 1.0
				} else {
					vel = float64(k[0]-'0') / 10.0
				}
				seq.SetStepVelocity(&m.pat, m.cursorT, m.cursorS, vel)
				m.statusMsg = fmt.Sprintf("Step velocity set to %.1f", vel)
				m.pushPattern()
			}
		}

	case engine.TickMsg:
		_ = v
	}

	return m, nil
}

func (m Model) View() string {
	// ANSI capability detection
	profile := termenv.EnvColorProfile()
	ansiOK := profile != termenv.Ascii
	ansiClearEOL := ""
	if ansiOK {
		// Reset attributes and clear to end-of-line to avoid terminal artifacts
		// when Bubble Tea's diff renderer updates parts of a line.
		ansiClearEOL = "\x1b[0m\x1b[K"
	}

	// styles (ONLY used when ansiOK)
	titleStyle := lipgloss.NewStyle()
	helpStyle := lipgloss.NewStyle()
	boxStyle := lipgloss.NewStyle().Padding(0, 1)

	curStyle := lipgloss.NewStyle()
	onStyle := lipgloss.NewStyle()
	muteStyle := lipgloss.NewStyle()

	if ansiOK {
		titleStyle = titleStyle.Bold(true)
		helpStyle = helpStyle.Faint(true)
		curStyle = curStyle.Reverse(true)
		onStyle = onStyle.Bold(true)
		muteStyle = muteStyle.Faint(true)
	}

	playhead := m.eng.Playhead()

	head := fmt.Sprintf("%s  BPM:%d  %s",
		titleStyle.Render("tui-fl (terminal groovebox)"),
		m.bpm,
		func() string {
			if m.isPlaying {
				return "▶"
			}
			return "■"
		}(),
	)

	// ---- Compute stable prefix width using RAW (unstyled) prefixes ----
	prefixW := 0
	prefixRaw := make([]string, len(m.pat.Tracks))

	for t := 0; t < len(m.pat.Tracks); t++ {
		tr := m.pat.Tracks[t]

		name := tr.Name
		if name == "" {
			name = fmt.Sprintf("T%02d", t+1)
		}
		if len(name) > 5 {
			name = name[:5]
		}
		left := fmt.Sprintf("%-5s", name)

		inst := tr.Inst.String()
		vol := fmt.Sprintf("%3.0f%%", tr.Vol*100)
		meta := fmt.Sprintf("(%-5s %s)", inst, vol)

		raw := left + " " + meta + " " // includes trailing space
		prefixRaw[t] = raw

		w := lipgloss.Width(raw)
		if w > prefixW {
			prefixW = w
		}
	}

	var b strings.Builder
	b.WriteString(head + "\n")
	b.WriteString(boxStyle.Render(m.statusMsg) + "\n\n")

	// Step labels line: indent by exact prefix width
	b.WriteString(strings.Repeat(" ", prefixW))
	for s := 0; s < m.pat.Steps; s++ {
		lbl := fmt.Sprintf("%02d", s+1)
		if ansiOK && s == playhead {
			lbl = curStyle.Render(lbl)
		}
		b.WriteString(lbl + " ")
	}
	b.WriteString(ansiClearEOL + "\n")

	// Track rows
	padPrefix := lipgloss.NewStyle().Width(prefixW)

	for t := 0; t < len(m.pat.Tracks); t++ {
		tr := m.pat.Tracks[t]

		// CRITICAL FIX:
		// Pad/truncate RAW text first (no ANSI), THEN apply styles.
		rawPadded := padPrefix.Render(prefixRaw[t])

		prefix := rawPadded
		if ansiOK {
			if t == m.selectedT {
				prefix = curStyle.Render(prefix)
			}
			if tr.Mute {
				prefix = muteStyle.Render(prefix)
			}
		}
		b.WriteString(prefix)

		for s := 0; s < m.pat.Steps; s++ {
			base := " . "
			if tr.Steps[s] {
				base = RenderVelCell(tr.Vels[s])
			}

			isCursor := (t == m.cursorT && s == m.cursorS)
			isPlayhead := (s == playhead)

			// Use a visible cursor marker so the renderer repaints reliably.
			cellText := base
			if isCursor {
				inner := strings.TrimSpace(base)
				if inner == "" {
					inner = "."
				}
				r := []rune(inner)
				ch := r[0]
				cellText = fmt.Sprintf("[%c]", ch) // fixed 3-column width
			}

			if ansiOK {
				// Compose a single style per cell to avoid nested SGR resets.
				st := lipgloss.NewStyle()
				if tr.Steps[s] {
					st = st.Bold(true)
				}
				if isPlayhead {
					st = st.Underline(true)
				}
				if isCursor {
					st = st.Reverse(true)
				}
				b.WriteString(st.Render(cellText))
			} else {
				cellText = lipgloss.NewStyle().Width(3).Align(lipgloss.Center).Render(cellText)
				b.WriteString(cellText)
			}
		}
		b.WriteString(ansiClearEOL + "\n")
	}

	b.WriteString("\n")
	b.WriteString(helpStyle.Render(HelpLine))
	b.WriteString("\n")

	return b.String()
}

func (m *Model) pushPattern() {
	m.eng.SetPattern(m.pat)
}
