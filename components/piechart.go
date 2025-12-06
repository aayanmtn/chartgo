package components

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"chartgo/styles"
	"chartgo/utils"
)

type PieChart struct {
	data       []float64
	labels     []string
	width      int
	title      string
	titleStyle lipgloss.Style
	labelStyle lipgloss.Style
	border     lipgloss.Style
	barChar    string
}

func NewPieChart(data []float64, labels []string) *PieChart {
	return &PieChart{
		data:       data,
		labels:     labels,
		width:      50,
		title:      "",
		titleStyle: styles.TitleStyle,
		labelStyle: styles.LabelStyle,
		border:     styles.BorderStyle,
		barChar:    "█",
	}
}

func (p *PieChart) SetData(data []float64) *PieChart {
	p.data = data
	return p
}

func (p *PieChart) SetLabels(labels []string) *PieChart {
	p.labels = labels
	return p
}

func (p *PieChart) SetWidth(width int) *PieChart {
	p.width = width
	return p
}

func (p *PieChart) SetTitle(title string) *PieChart {
	p.title = title
	return p
}

func (p *PieChart) SetBarChar(char string) *PieChart {
	p.barChar = char
	return p
}

func (p *PieChart) SetBorderStyle(style lipgloss.Style) *PieChart {
	p.border = style
	return p
}

func (p *PieChart) Init() tea.Cmd {
	return nil
}

func (p *PieChart) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	return p, nil
}

func (p *PieChart) View() string {
	if len(p.data) == 0 {
		return p.border.Render("No data")
	}

	total := utils.Sum(p.data)
	if total == 0 {
		return p.border.Render("No data (sum is zero)")
	}

	barWidth := p.width - 4

	var stackedBar string
	for i, v := range p.data {
		proportion := v / total
		segmentLen := int(proportion * float64(barWidth))
		if segmentLen < 1 && v > 0 {
			segmentLen = 1
		}
		segment := strings.Repeat(p.barChar, segmentLen)
		styledSegment := styles.BarStyleAt(i).Render(segment)
		stackedBar += styledSegment
	}

	var legendLines []string
	for i, v := range p.data {
		label := ""
		if i < len(p.labels) {
			label = p.labels[i]
		} else {
			label = fmt.Sprintf("Item %d", i+1)
		}

		percentage := (v / total) * 100
		colorDot := styles.BarStyleAt(i).Render("●")
		legendLine := fmt.Sprintf("%s %s: %.1f (%.1f%%)", colorDot, label, v, percentage)
		legendLines = append(legendLines, p.labelStyle.Render(legendLine))
	}

	legend := strings.Join(legendLines, "\n")

	content := lipgloss.JoinVertical(lipgloss.Left,
		stackedBar,
		"",
		legend,
	)

	if p.title != "" {
		titleRendered := p.titleStyle.Render(p.title)
		content = lipgloss.JoinVertical(lipgloss.Left, titleRendered, "", content)
	}

	return p.border.Render(content)
}
