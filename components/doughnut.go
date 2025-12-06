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

type DoughnutChart struct {
        data        []float64
        labels      []string
        width       int
        height      int
        title       string
        centerLabel string
        titleStyle  lipgloss.Style
        labelStyle  lipgloss.Style
        border      lipgloss.Style
}

func NewDoughnutChart(data []float64, labels []string) *DoughnutChart {
        return &DoughnutChart{
                data:        data,
                labels:      labels,
                width:       20,
                height:      10,
                title:       "",
                centerLabel: "",
                titleStyle:  styles.TitleStyle,
                labelStyle:  styles.LabelStyle,
                border:      styles.BorderStyle,
        }
}

func (d *DoughnutChart) SetData(data []float64) *DoughnutChart {
        d.data = data
        return d
}

func (d *DoughnutChart) SetLabels(labels []string) *DoughnutChart {
        d.labels = labels
        return d
}

func (d *DoughnutChart) SetWidth(width int) *DoughnutChart {
        d.width = width
        return d
}

func (d *DoughnutChart) SetHeight(height int) *DoughnutChart {
        d.height = height
        return d
}

func (d *DoughnutChart) SetTitle(title string) *DoughnutChart {
        d.title = title
        return d
}

func (d *DoughnutChart) SetCenterLabel(label string) *DoughnutChart {
        d.centerLabel = label
        return d
}

func (d *DoughnutChart) SetBorderStyle(style lipgloss.Style) *DoughnutChart {
        d.border = style
        return d
}

func (d *DoughnutChart) Init() tea.Cmd {
        return nil
}

func (d *DoughnutChart) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
        return d, nil
}

func (d *DoughnutChart) View() string {
        if len(d.data) == 0 {
                return d.border.Render("No data")
        }

        total := utils.Sum(d.data)
        if total == 0 {
                return d.border.Render("No data (sum is zero)")
        }

        c := canvas.New(d.width, d.height)
        pixelWidth := c.PixelWidth()
        pixelHeight := c.PixelHeight()

        centerX := float64(pixelWidth) / 2
        centerY := float64(pixelHeight) / 2
        outerRadius := math.Min(centerX, centerY) - 1
        innerRadius := outerRadius * 0.5

        startAngle := -math.Pi / 2
        for _, v := range d.data {
                proportion := v / total
                endAngle := startAngle + proportion*2*math.Pi

                for angle := startAngle; angle < endAngle; angle += 0.02 {
                        for r := innerRadius; r <= outerRadius; r += 0.5 {
                                px := int(math.Round(centerX + r*math.Cos(angle)))
                                py := int(math.Round(centerY + r*math.Sin(angle)))
                                c.Set(px, py)
                        }
                }
                startAngle = endAngle
        }

        chartContent := styles.LineStyle.Render(c.Render())

        var legendLines []string
        for i, v := range d.data {
                label := ""
                if i < len(d.labels) {
                        label = d.labels[i]
                } else {
                        label = fmt.Sprintf("Item %d", i+1)
                }

                percentage := (v / total) * 100
                colorDot := styles.BarStyleAt(i).Render("█")
                legendLine := fmt.Sprintf("%s %s: %.1f%%", colorDot, label, percentage)
                legendLines = append(legendLines, d.labelStyle.Render(legendLine))
        }

        legend := strings.Join(legendLines, "\n")

        chartRow := lipgloss.JoinHorizontal(lipgloss.Top, chartContent, "  ", legend)

        var result string
        if d.title != "" {
                titleRendered := d.titleStyle.Render(d.title)
                result = lipgloss.JoinVertical(lipgloss.Left, titleRendered, chartRow)
        } else {
                result = chartRow
        }

        return d.border.Render(result)
}
