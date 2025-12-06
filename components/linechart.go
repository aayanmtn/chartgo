package components

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"chartgo/canvas"
	"chartgo/styles"
	"chartgo/utils"
)

type LineChart struct {
	data       []float64
	width      int
	height     int
	title      string
	style      lipgloss.Style
	titleStyle lipgloss.Style
	border     lipgloss.Style
}

func NewLineChart(data []float64) *LineChart {
	return &LineChart{
		data:       data,
		width:      40,
		height:     10,
		title:      "",
		style:      styles.LineStyle,
		titleStyle: styles.TitleStyle,
		border:     styles.BorderStyle,
	}
}

func (l *LineChart) SetData(data []float64) *LineChart {
	l.data = data
	return l
}

func (l *LineChart) SetWidth(width int) *LineChart {
	l.width = width
	return l
}

func (l *LineChart) SetHeight(height int) *LineChart {
	l.height = height
	return l
}

func (l *LineChart) SetTitle(title string) *LineChart {
	l.title = title
	return l
}

func (l *LineChart) SetStyle(style lipgloss.Style) *LineChart {
	l.style = style
	return l
}

func (l *LineChart) SetBorderStyle(style lipgloss.Style) *LineChart {
	l.border = style
	return l
}

func (l *LineChart) Init() tea.Cmd {
	return nil
}

func (l *LineChart) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	return l, nil
}

func (l *LineChart) View() string {
	if len(l.data) == 0 {
		return l.border.Render("No data")
	}

	c := canvas.New(l.width, l.height)

	minVal := utils.Min(l.data)
	maxVal := utils.Max(l.data)

	if minVal == maxVal {
		maxVal = minVal + 1
	}

	pixelWidth := c.PixelWidth()
	pixelHeight := c.PixelHeight()

	points := make([][2]int, len(l.data))
	for i, v := range l.data {
		x := int(utils.Scale(float64(i), 0, float64(len(l.data)-1), 0, float64(pixelWidth-1)))
		y := int(utils.Scale(v, minVal, maxVal, float64(pixelHeight-1), 0))
		y = utils.MinInt(utils.MaxInt(y, 0), pixelHeight-1)
		x = utils.MinInt(utils.MaxInt(x, 0), pixelWidth-1)
		points[i] = [2]int{x, y}
	}

	for i := 0; i < len(points)-1; i++ {
		c.DrawLine(points[i][0], points[i][1], points[i+1][0], points[i+1][1])
	}

	chartContent := l.style.Render(c.Render())

	var result string
	if l.title != "" {
		titleRendered := l.titleStyle.Render(l.title)
		result = lipgloss.JoinVertical(lipgloss.Left, titleRendered, chartContent)
	} else {
		result = chartContent
	}

	return l.border.Render(result)
}
