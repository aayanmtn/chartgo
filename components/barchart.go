package components

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"chartgo/styles"
	"chartgo/utils"
)

type BarChart struct {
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

func NewBarChart(data []float64, labels []string) *BarChart {
	return &BarChart{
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

func (b *BarChart) SetData(data []float64) *BarChart {
	b.data = data
	return b
}

func (b *BarChart) SetLabels(labels []string) *BarChart {
	b.labels = labels
	return b
}

func (b *BarChart) SetWidth(width int) *BarChart {
	b.width = width
	return b
}

func (b *BarChart) SetTitle(title string) *BarChart {
	b.title = title
	return b
}

func (b *BarChart) SetShowValues(show bool) *BarChart {
	b.showValues = show
	return b
}

func (b *BarChart) SetBarChar(char string) *BarChart {
	b.barChar = char
	return b
}

func (b *BarChart) SetBorderStyle(style lipgloss.Style) *BarChart {
	b.border = style
	return b
}

func (b *BarChart) Init() tea.Cmd {
	return nil
}

func (b *BarChart) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	return b, nil
}

func (b *BarChart) View() string {
	if len(b.data) == 0 {
		return b.border.Render("No data")
	}

	maxVal := utils.Max(b.data)
	if maxVal == 0 {
		maxVal = 1
	}

	labelWidth := utils.MaxStringLen(b.labels)
	if labelWidth < 5 {
		labelWidth = 5
	}

	barAreaWidth := b.width - labelWidth - 3
	if barAreaWidth < 10 {
		barAreaWidth = 10
	}

	var lines []string
	for i, v := range b.data {
		label := ""
		if i < len(b.labels) {
			label = b.labels[i]
		} else {
			label = fmt.Sprintf("Item %d", i+1)
		}

		barLen := int((v / maxVal) * float64(barAreaWidth))
		if barLen < 0 {
			barLen = 0
		}
		bar := strings.Repeat(b.barChar, barLen)

		barStyled := styles.BarStyleAt(i).Render(bar)
		labelStyled := b.labelStyle.Width(labelWidth).Render(label)

		line := labelStyled + " " + barStyled
		if b.showValues {
			valueStr := fmt.Sprintf(" %.1f", v)
			line += styles.LabelStyle.Render(valueStr)
		}
		lines = append(lines, line)
	}

	content := strings.Join(lines, "\n")

	if b.title != "" {
		titleRendered := b.titleStyle.Render(b.title)
		content = lipgloss.JoinVertical(lipgloss.Left, titleRendered, "", content)
	}

	return b.border.Render(content)
}
