package styles

import "github.com/charmbracelet/lipgloss"

var (
	Cyan       = lipgloss.Color("#00FFFF")
	Purple     = lipgloss.Color("#9D4EDD")
	Magenta    = lipgloss.Color("#FF00FF")
	Neon       = lipgloss.Color("#39FF14")
	Pink       = lipgloss.Color("#FF6EC7")
	Orange     = lipgloss.Color("#FF6600")
	Yellow     = lipgloss.Color("#FFFF00")
	Blue       = lipgloss.Color("#0080FF")
	DarkBg     = lipgloss.Color("#1a1a2e")
	BorderGray = lipgloss.Color("#444466")
	TextWhite  = lipgloss.Color("#FFFFFF")
	TextDim    = lipgloss.Color("#888888")
)

var ChartColors = []lipgloss.Color{
	Cyan,
	Purple,
	Magenta,
	Neon,
	Pink,
	Orange,
	Yellow,
	Blue,
}

var BorderStyle = lipgloss.NewStyle().
	Border(lipgloss.RoundedBorder()).
	BorderForeground(BorderGray).
	Padding(0, 1)

var TitleStyle = lipgloss.NewStyle().
	Foreground(Cyan).
	Bold(true)

var ValueStyle = lipgloss.NewStyle().
	Foreground(TextWhite).
	Bold(true)

var LabelStyle = lipgloss.NewStyle().
	Foreground(TextDim)

var BarStyle = lipgloss.NewStyle().
	Foreground(Cyan)

var LineStyle = lipgloss.NewStyle().
	Foreground(Purple)

func ColorAt(index int) lipgloss.Color {
	return ChartColors[index%len(ChartColors)]
}

func BarStyleAt(index int) lipgloss.Style {
	return lipgloss.NewStyle().Foreground(ColorAt(index))
}
