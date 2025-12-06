package components

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"chartgo/styles"
	"chartgo/utils"
)

type FunnelChart struct {
	data       []float64
	labels     []string
	width      int
	title      string
	titleStyle lipgloss.Style
	labelStyle lipgloss.Style
	border     lipgloss.Style
	barChar    string
	showValues bool
}

func NewFunnelChart(data []float64, labels []string) *FunnelChart {
	return &FunnelChart{
		data:       data,
		labels:     labels,
		width:      50,
		title:      "",
		titleStyle: styles.TitleStyle,
		labelStyle: styles.LabelStyle,
		border:     styles.BorderStyle,
		barChar:    "█",
		showValues: true,
	}
}

func (f *FunnelChart) SetData(data []float64) *FunnelChart {
	f.data = data
	return f
}

func (f *FunnelChart) SetLabels(labels []string) *FunnelChart {
	f.labels = labels
	return f
}

func (f *FunnelChart) SetWidth(width int) *FunnelChart {
	f.width = width
	return f
}

func (f *FunnelChart) SetTitle(title string) *FunnelChart {
	f.title = title
	return f
}

func (f *FunnelChart) SetShowValues(show bool) *FunnelChart {
	f.showValues = show
	return f
}

func (f *FunnelChart) SetBarChar(char string) *FunnelChart {
	f.barChar = char
	return f
}

func (f *FunnelChart) SetBorderStyle(style lipgloss.Style) *FunnelChart {
	f.border = style
	return f
}

func (f *FunnelChart) Init() tea.Cmd {
	return nil
}

func (f *FunnelChart) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	return f, nil
}

func (f *FunnelChart) View() string {
	if len(f.data) == 0 {
		return f.border.Render("No data")
	}

	maxVal := utils.Max(f.data)
	if maxVal == 0 {
		maxVal = 1
	}

	maxBarWidth := f.width - 4

	var lines []string
	for i, v := range f.data {
		label := ""
		if i < len(f.labels) {
			label = f.labels[i]
		} else {
			label = fmt.Sprintf("Stage %d", i+1)
		}

		barLen := int((v / maxVal) * float64(maxBarWidth))
		if barLen < 1 {
			barLen = 1
		}
		bar := strings.Repeat(f.barChar, barLen)
		barStyled := styles.BarStyleAt(i).Render(bar)

		centeredBar := lipgloss.PlaceHorizontal(f.width-2, lipgloss.Center, barStyled)
		lines = append(lines, centeredBar)

		labelLine := label
		if f.showValues {
			labelLine = fmt.Sprintf("%s: %.0f", label, v)
		}
		labelStyled := f.labelStyle.Render(labelLine)
		centeredLabel := lipgloss.PlaceHorizontal(f.width-2, lipgloss.Center, labelStyled)
		lines = append(lines, centeredLabel)

		if i < len(f.data)-1 {
			lines = append(lines, "")
		}
	}

	content := strings.Join(lines, "\n")

	if f.title != "" {
		titleRendered := f.titleStyle.Render(f.title)
		titleCentered := lipgloss.PlaceHorizontal(f.width-2, lipgloss.Center, titleRendered)
		content = lipgloss.JoinVertical(lipgloss.Left, titleCentered, "", content)
	}

	return f.border.Render(content)
}
