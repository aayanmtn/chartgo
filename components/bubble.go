package components

import (
	"math"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"chartgo/canvas"
	"chartgo/styles"
	"chartgo/utils"
)

type BubblePoint struct {
	X    float64
	Y    float64
	Size float64
}

type BubbleChart struct {
	data       []BubblePoint
	width      int
	height     int
	title      string
	style      lipgloss.Style
	titleStyle lipgloss.Style
	border     lipgloss.Style
	maxRadius  int
}

func NewBubbleChart(data []BubblePoint) *BubbleChart {
	return &BubbleChart{
		data:       data,
		width:      40,
		height:     10,
		title:      "",
		style:      styles.LineStyle,
		titleStyle: styles.TitleStyle,
		border:     styles.BorderStyle,
		maxRadius:  6,
	}
}

func (b *BubbleChart) SetData(data []BubblePoint) *BubbleChart {
	b.data = data
	return b
}

func (b *BubbleChart) SetWidth(width int) *BubbleChart {
	b.width = width
	return b
}

func (b *BubbleChart) SetHeight(height int) *BubbleChart {
	b.height = height
	return b
}

func (b *BubbleChart) SetTitle(title string) *BubbleChart {
	b.title = title
	return b
}

func (b *BubbleChart) SetStyle(style lipgloss.Style) *BubbleChart {
	b.style = style
	return b
}

func (b *BubbleChart) SetBorderStyle(style lipgloss.Style) *BubbleChart {
	b.border = style
	return b
}

func (b *BubbleChart) SetMaxRadius(r int) *BubbleChart {
	b.maxRadius = r
	return b
}

func (b *BubbleChart) Init() tea.Cmd {
	return nil
}

func (b *BubbleChart) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	return b, nil
}

func (b *BubbleChart) View() string {
	if len(b.data) == 0 {
		return b.border.Render("No data")
	}

	c := canvas.New(b.width, b.height)

	var xVals, yVals, sizeVals []float64
	for _, p := range b.data {
		xVals = append(xVals, p.X)
		yVals = append(yVals, p.Y)
		sizeVals = append(sizeVals, p.Size)
	}

	minX, maxX := utils.Min(xVals), utils.Max(xVals)
	minY, maxY := utils.Min(yVals), utils.Max(yVals)
	minSize, maxSize := utils.Min(sizeVals), utils.Max(sizeVals)

	if minX == maxX {
		maxX = minX + 1
	}
	if minY == maxY {
		maxY = minY + 1
	}
	if minSize == maxSize {
		maxSize = minSize + 1
	}

	pixelWidth := c.PixelWidth()
	pixelHeight := c.PixelHeight()

	for _, p := range b.data {
		px := int(math.Round(utils.Scale(p.X, minX, maxX, float64(b.maxRadius), float64(pixelWidth-1-b.maxRadius))))
		py := int(math.Round(utils.Scale(p.Y, minY, maxY, float64(pixelHeight-1-b.maxRadius), float64(b.maxRadius))))
		radius := int(math.Round(utils.Scale(p.Size, minSize, maxSize, 1, float64(b.maxRadius))))

		px = utils.MinInt(utils.MaxInt(px, 0), pixelWidth-1)
		py = utils.MinInt(utils.MaxInt(py, 0), pixelHeight-1)

		if radius <= 1 {
			c.Set(px, py)
		} else {
			c.DrawCircle(px, py, radius)
		}
	}

	chartContent := b.style.Render(c.Render())

	var result string
	if b.title != "" {
		titleRendered := b.titleStyle.Render(b.title)
		result = lipgloss.JoinVertical(lipgloss.Left, titleRendered, chartContent)
	} else {
		result = chartContent
	}

	return b.border.Render(result)
}
