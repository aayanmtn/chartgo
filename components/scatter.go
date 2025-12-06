package components

import (
	"math"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"chartgo/canvas"
	"chartgo/styles"
	"chartgo/utils"
)

type Point struct {
	X float64
	Y float64
}

type ScatterChart struct {
	data       []Point
	width      int
	height     int
	title      string
	style      lipgloss.Style
	titleStyle lipgloss.Style
	border     lipgloss.Style
}

func NewScatterChart(data []Point) *ScatterChart {
	return &ScatterChart{
		data:       data,
		width:      40,
		height:     10,
		title:      "",
		style:      styles.LineStyle,
		titleStyle: styles.TitleStyle,
		border:     styles.BorderStyle,
	}
}

func (s *ScatterChart) SetData(data []Point) *ScatterChart {
	s.data = data
	return s
}

func (s *ScatterChart) SetWidth(width int) *ScatterChart {
	s.width = width
	return s
}

func (s *ScatterChart) SetHeight(height int) *ScatterChart {
	s.height = height
	return s
}

func (s *ScatterChart) SetTitle(title string) *ScatterChart {
	s.title = title
	return s
}

func (s *ScatterChart) SetStyle(style lipgloss.Style) *ScatterChart {
	s.style = style
	return s
}

func (s *ScatterChart) SetBorderStyle(style lipgloss.Style) *ScatterChart {
	s.border = style
	return s
}

func (s *ScatterChart) Init() tea.Cmd {
	return nil
}

func (s *ScatterChart) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	return s, nil
}

func (s *ScatterChart) View() string {
	if len(s.data) == 0 {
		return s.border.Render("No data")
	}

	c := canvas.New(s.width, s.height)

	var xVals, yVals []float64
	for _, p := range s.data {
		xVals = append(xVals, p.X)
		yVals = append(yVals, p.Y)
	}

	minX, maxX := utils.Min(xVals), utils.Max(xVals)
	minY, maxY := utils.Min(yVals), utils.Max(yVals)

	if minX == maxX {
		maxX = minX + 1
	}
	if minY == maxY {
		maxY = minY + 1
	}

	pixelWidth := c.PixelWidth()
	pixelHeight := c.PixelHeight()

	for _, p := range s.data {
		px := int(math.Round(utils.Scale(p.X, minX, maxX, 0, float64(pixelWidth-1))))
		py := int(math.Round(utils.Scale(p.Y, minY, maxY, float64(pixelHeight-1), 0)))
		px = utils.MinInt(utils.MaxInt(px, 0), pixelWidth-1)
		py = utils.MinInt(utils.MaxInt(py, 0), pixelHeight-1)
		c.Set(px, py)
	}

	chartContent := s.style.Render(c.Render())

	var result string
	if s.title != "" {
		titleRendered := s.titleStyle.Render(s.title)
		result = lipgloss.JoinVertical(lipgloss.Left, titleRendered, chartContent)
	} else {
		result = chartContent
	}

	return s.border.Render(result)
}
