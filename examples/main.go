package main

import (
        "fmt"
        "math"
        "math/rand"
        "os"
        "time"

        tea "github.com/charmbracelet/bubbletea"
        "github.com/charmbracelet/lipgloss"

        "chartgo/components"
        "chartgo/styles"
)

type tickMsg time.Time

type model struct {
        width      int
        height     int
        cpuData    []float64
        memData    []float64
        tick       int
        quitting   bool
}

func initialModel() model {
        return model{
                width:   80,
                height:  24,
                cpuData: generateSineData(30, 50, 30),
                memData: generateRandomData(30, 40, 80),
                tick:    0,
        }
}

func generateSineData(count int, base, amplitude float64) []float64 {
        data := make([]float64, count)
        for i := 0; i < count; i++ {
                data[i] = base + amplitude*math.Sin(float64(i)*0.3)
        }
        return data
}

func generateRandomData(count int, min, max float64) []float64 {
        data := make([]float64, count)
        for i := 0; i < count; i++ {
                data[i] = min + rand.Float64()*(max-min)
        }
        return data
}

func (m model) Init() tea.Cmd {
        return tea.Batch(tickCmd(), tea.EnterAltScreen)
}

func tickCmd() tea.Cmd {
        return tea.Tick(time.Second, func(t time.Time) tea.Msg {
                return tickMsg(t)
        })
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
        switch msg := msg.(type) {
        case tea.KeyMsg:
                switch msg.String() {
                case "q", "ctrl+c":
                        m.quitting = true
                        return m, tea.Quit
                }

        case tea.WindowSizeMsg:
                m.width = msg.Width
                m.height = msg.Height

        case tickMsg:
                m.tick++
                newCPU := 50 + 30*math.Sin(float64(m.tick)*0.3) + rand.Float64()*5
                m.cpuData = append(m.cpuData[1:], newCPU)

                newMem := m.memData[len(m.memData)-1] + (rand.Float64()-0.5)*5
                if newMem > 90 {
                        newMem = 90
                }
                if newMem < 40 {
                        newMem = 40
                }
                m.memData = append(m.memData[1:], newMem)

                return m, tickCmd()
        }

        return m, nil
}

func (m model) View() string {
        if m.quitting {
                return "Goodbye!\n"
        }

        headerStyle := lipgloss.NewStyle().
                Foreground(styles.Cyan).
                Bold(true).
                Padding(0, 1)

        header := headerStyle.Render("ChartGo Demo Dashboard - Press 'q' to quit")

        cpuKPI := components.NewKPICard("CPU", fmt.Sprintf("%.1f%%", m.cpuData[len(m.cpuData)-1])).
                SetWidth(15)

        memKPI := components.NewKPICard("Memory", fmt.Sprintf("%.1f%%", m.memData[len(m.memData)-1])).
                SetWidth(15)

        uptimeKPI := components.NewKPICard("Uptime", fmt.Sprintf("%ds", m.tick)).
                SetWidth(15)

        kpiRow := lipgloss.JoinHorizontal(lipgloss.Top,
                cpuKPI.View(),
                "  ",
                memKPI.View(),
                "  ",
                uptimeKPI.View(),
        )

        cpuChart := components.NewLineChart(m.cpuData).
                SetWidth(35).
                SetHeight(8).
                SetTitle("CPU Usage")

        memChart := components.NewLineChart(m.memData).
                SetWidth(35).
                SetHeight(8).
                SetTitle("Memory Usage").
                SetStyle(lipgloss.NewStyle().Foreground(styles.Magenta))

        chartsRow := lipgloss.JoinHorizontal(lipgloss.Top,
                cpuChart.View(),
                "  ",
                memChart.View(),
        )

        barData := []float64{85, 72, 65, 48, 30}
        barLabels := []string{"Chrome", "Node.js", "Docker", "Slack", "VSCode"}
        barChart := components.NewBarChart(barData, barLabels).
                SetWidth(35).
                SetTitle("Process CPU %")

        funnelData := []float64{1000, 750, 400, 200, 50}
        funnelLabels := []string{"Visitors", "Signups", "Trials", "Paid", "Enterprise"}
        funnelChart := components.NewFunnelChart(funnelData, funnelLabels).
                SetWidth(35).
                SetTitle("Conversion Funnel")

        bottomRow := lipgloss.JoinHorizontal(lipgloss.Top,
                barChart.View(),
                "  ",
                funnelChart.View(),
        )

        pieData := []float64{45, 25, 15, 10, 5}
        pieLabels := []string{"API Calls", "Database", "Cache", "Auth", "Other"}
        pieChart := components.NewPieChart(pieData, pieLabels).
                SetWidth(40).
                SetTitle("Request Distribution")

        // New chart types row
        scatterData := []components.Point{
                {X: 1, Y: 2}, {X: 2, Y: 4}, {X: 3, Y: 3}, {X: 4, Y: 5},
                {X: 5, Y: 4}, {X: 6, Y: 6}, {X: 7, Y: 5}, {X: 8, Y: 7},
        }
        scatterChart := components.NewScatterChart(scatterData).
                SetWidth(25).
                SetHeight(8).
                SetTitle("Scatter Plot")

        bubbleData := []components.BubblePoint{
                {X: 1, Y: 3, Size: 10}, {X: 3, Y: 5, Size: 20}, {X: 5, Y: 2, Size: 15},
                {X: 7, Y: 6, Size: 25}, {X: 9, Y: 4, Size: 12},
        }
        bubbleChart := components.NewBubbleChart(bubbleData).
                SetWidth(25).
                SetHeight(8).
                SetTitle("Bubble Chart")

        newChartsRow := lipgloss.JoinHorizontal(lipgloss.Top,
                scatterChart.View(),
                "  ",
                bubbleChart.View(),
        )

        // Radar and Doughnut row
        radarData := []float64{85, 70, 90, 60, 75}
        radarLabels := []string{"Speed", "Power", "Range", "Armor", "Magic"}
        radarChart := components.NewRadarChart(radarData, radarLabels).
                SetWidth(20).
                SetHeight(10).
                SetTitle("Stats Radar")

        doughnutData := []float64{40, 30, 20, 10}
        doughnutLabels := []string{"React", "Vue", "Angular", "Svelte"}
        doughnutChart := components.NewDoughnutChart(doughnutData, doughnutLabels).
                SetWidth(20).
                SetHeight(10).
                SetTitle("Framework Usage")

        polarData := []float64{50, 75, 60, 90, 45}
        polarLabels := []string{"Jan", "Feb", "Mar", "Apr", "May"}
        polarChart := components.NewPolarAreaChart(polarData, polarLabels).
                SetWidth(20).
                SetHeight(10).
                SetTitle("Monthly Sales")

        circleChartsRow := lipgloss.JoinHorizontal(lipgloss.Top,
                radarChart.View(),
                " ",
                doughnutChart.View(),
                " ",
                polarChart.View(),
        )

        content := lipgloss.JoinVertical(lipgloss.Left,
                header,
                "",
                kpiRow,
                "",
                chartsRow,
                "",
                bottomRow,
                "",
                pieChart.View(),
                "",
                newChartsRow,
                "",
                circleChartsRow,
        )

        return content
}

func main() {
        rand.Seed(time.Now().UnixNano())

        p := tea.NewProgram(initialModel(), tea.WithAltScreen())
        if _, err := p.Run(); err != nil {
                fmt.Printf("Error running program: %v\n", err)
                os.Exit(1)
        }
}
