package components

import (
        "math"
        "strings"

        tea "github.com/charmbracelet/bubbletea"
        "github.com/charmbracelet/lipgloss"

        "chartgo/canvas"
        "chartgo/styles"
        "chartgo/utils"
)

type RadarChart struct {
        data       []float64
        labels     []string
        width      int
        height     int
        title      string
        style      lipgloss.Style
        titleStyle lipgloss.Style
        border     lipgloss.Style
}

func NewRadarChart(data []float64, labels []string) *RadarChart {
        return &RadarChart{
                data:       data,
                labels:     labels,
                width:      20,
                height:     10,
                title:      "",
                style:      styles.LineStyle,
                titleStyle: styles.TitleStyle,
                border:     styles.BorderStyle,
        }
}

func (r *RadarChart) SetData(data []float64) *RadarChart {
        r.data = data
        return r
}

func (r *RadarChart) SetLabels(labels []string) *RadarChart {
        r.labels = labels
        return r
}

func (r *RadarChart) SetWidth(width int) *RadarChart {
        r.width = width
        return r
}

func (r *RadarChart) SetHeight(height int) *RadarChart {
        r.height = height
        return r
}

func (r *RadarChart) SetTitle(title string) *RadarChart {
        r.title = title
        return r
}

func (r *RadarChart) SetStyle(style lipgloss.Style) *RadarChart {
        r.style = style
        return r
}

func (r *RadarChart) SetBorderStyle(style lipgloss.Style) *RadarChart {
        r.border = style
        return r
}

func (r *RadarChart) Init() tea.Cmd {
        return nil
}

func (r *RadarChart) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
        return r, nil
}

func (r *RadarChart) View() string {
        if len(r.data) == 0 {
                return r.border.Render("No data")
        }

        n := len(r.data)
        if n < 3 {
                return r.border.Render("Need at least 3 data points")
        }

        c := canvas.New(r.width, r.height)
        pixelWidth := c.PixelWidth()
        pixelHeight := c.PixelHeight()

        centerX := float64(pixelWidth) / 2
        centerY := float64(pixelHeight) / 2
        radius := math.Min(centerX, centerY) - 2

        normalized := utils.Normalize(r.data)

        angleStep := 2 * math.Pi / float64(n)
        startAngle := -math.Pi / 2

        for i := 0; i < n; i++ {
                angle := startAngle + float64(i)*angleStep
                endX := int(math.Round(centerX + radius*math.Cos(angle)))
                endY := int(math.Round(centerY + radius*math.Sin(angle)))
                c.DrawLine(int(centerX), int(centerY), endX, endY)
        }

        for ring := 1; ring <= 3; ring++ {
                ringRadius := radius * float64(ring) / 3
                for i := 0; i < n; i++ {
                        angle1 := startAngle + float64(i)*angleStep
                        angle2 := startAngle + float64((i+1)%n)*angleStep
                        x1 := int(math.Round(centerX + ringRadius*math.Cos(angle1)))
                        y1 := int(math.Round(centerY + ringRadius*math.Sin(angle1)))
                        x2 := int(math.Round(centerX + ringRadius*math.Cos(angle2)))
                        y2 := int(math.Round(centerY + ringRadius*math.Sin(angle2)))
                        c.DrawLine(x1, y1, x2, y2)
                }
        }

        points := make([][2]int, n)
        for i := 0; i < n; i++ {
                angle := startAngle + float64(i)*angleStep
                pointRadius := radius * normalized[i]
                px := int(math.Round(centerX + pointRadius*math.Cos(angle)))
                py := int(math.Round(centerY + pointRadius*math.Sin(angle)))
                points[i] = [2]int{px, py}
        }

        for i := 0; i < n; i++ {
                next := (i + 1) % n
                c.DrawLineWithColor(points[i][0], points[i][1], points[next][0], points[next][1], i)
        }

        for i, pt := range points {
                c.FillCircleWithColor(pt[0], pt[1], 1, i)
        }

        chartContent := c.RenderWithColors()

        var legendLines []string
        for i := 0; i < n && i < len(r.labels); i++ {
                legendLine := styles.BarStyleAt(i).Render("●") + " " + r.labels[i]
                legendLines = append(legendLines, r.labelStyle().Render(legendLine))
        }
        legend := strings.Join(legendLines, "\n")

        chartRow := lipgloss.JoinHorizontal(lipgloss.Top, chartContent, "  ", legend)

        var result string
        if r.title != "" {
                titleRendered := r.titleStyle.Render(r.title)
                result = lipgloss.JoinVertical(lipgloss.Left, titleRendered, chartRow)
        } else {
                result = chartRow
        }

        return r.border.Render(result)
}

func (r *RadarChart) labelStyle() lipgloss.Style {
        return styles.LabelStyle
}
