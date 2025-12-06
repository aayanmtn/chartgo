package components

import (
        "fmt"
        "math"
        "strings"

        tea "github.com/charmbracelet/bubbletea"
        "github.com/charmbracelet/lipgloss"

        "chartgo/canvas"
        "chartgo/styles"
        "chartgo/utils"
)

type PolarAreaChart struct {
        data       []float64
        labels     []string
        width      int
        height     int
        title      string
        titleStyle lipgloss.Style
        labelStyle lipgloss.Style
        border     lipgloss.Style
}

func NewPolarAreaChart(data []float64, labels []string) *PolarAreaChart {
        return &PolarAreaChart{
                data:       data,
                labels:     labels,
                width:      20,
                height:     10,
                title:      "",
                titleStyle: styles.TitleStyle,
                labelStyle: styles.LabelStyle,
                border:     styles.BorderStyle,
        }
}

func (p *PolarAreaChart) SetData(data []float64) *PolarAreaChart {
        p.data = data
        return p
}

func (p *PolarAreaChart) SetLabels(labels []string) *PolarAreaChart {
        p.labels = labels
        return p
}

func (p *PolarAreaChart) SetWidth(width int) *PolarAreaChart {
        p.width = width
        return p
}

func (p *PolarAreaChart) SetHeight(height int) *PolarAreaChart {
        p.height = height
        return p
}

func (p *PolarAreaChart) SetTitle(title string) *PolarAreaChart {
        p.title = title
        return p
}

func (p *PolarAreaChart) SetBorderStyle(style lipgloss.Style) *PolarAreaChart {
        p.border = style
        return p
}

func (p *PolarAreaChart) Init() tea.Cmd {
        return nil
}

func (p *PolarAreaChart) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
        return p, nil
}

func (p *PolarAreaChart) View() string {
        if len(p.data) == 0 {
                return p.border.Render("No data")
        }

        n := len(p.data)
        if n < 2 {
                return p.border.Render("Need at least 2 data points")
        }

        c := canvas.New(p.width, p.height)
        pixelWidth := c.PixelWidth()
        pixelHeight := c.PixelHeight()

        centerX := float64(pixelWidth) / 2
        centerY := float64(pixelHeight) / 2
        maxRadius := math.Min(centerX, centerY) - 1

        normalized := utils.Normalize(p.data)

        angleStep := 2 * math.Pi / float64(n)
        startAngle := -math.Pi / 2

        for i := 0; i < n; i++ {
                segmentStartAngle := startAngle + float64(i)*angleStep
                segmentEndAngle := segmentStartAngle + angleStep
                segmentRadius := maxRadius * normalized[i]

                if segmentRadius < 1 {
                        continue
                }

                for angle := segmentStartAngle; angle < segmentEndAngle; angle += 0.02 {
                        for r := 0.0; r <= segmentRadius; r += 0.5 {
                                px := int(math.Round(centerX + r*math.Cos(angle)))
                                py := int(math.Round(centerY + r*math.Sin(angle)))
                                c.SetWithColor(px, py, i)
                        }
                }

                edgeX := int(math.Round(centerX + segmentRadius*math.Cos(segmentEndAngle)))
                edgeY := int(math.Round(centerY + segmentRadius*math.Sin(segmentEndAngle)))
                c.DrawLineWithColor(int(centerX), int(centerY), edgeX, edgeY, i)
        }

        chartContent := c.RenderWithColors()

        total := utils.Sum(p.data)
        var legendLines []string
        for i, v := range p.data {
                label := ""
                if i < len(p.labels) {
                        label = p.labels[i]
                } else {
                        label = fmt.Sprintf("Item %d", i+1)
                }

                percentage := 0.0
                if total > 0 {
                        percentage = (v / total) * 100
                }
                colorDot := styles.BarStyleAt(i).Render("█")
                legendLine := fmt.Sprintf("%s %s: %.1f%%", colorDot, label, percentage)
                legendLines = append(legendLines, p.labelStyle.Render(legendLine))
        }

        legend := strings.Join(legendLines, "\n")

        chartRow := lipgloss.JoinHorizontal(lipgloss.Top, chartContent, "  ", legend)

        var result string
        if p.title != "" {
                titleRendered := p.titleStyle.Render(p.title)
                result = lipgloss.JoinVertical(lipgloss.Left, titleRendered, chartRow)
        } else {
                result = chartRow
        }

        return p.border.Render(result)
}
