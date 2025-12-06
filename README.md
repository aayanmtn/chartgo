# ChartGo

A lightweight, high-performance charting library for Go Terminal User Interfaces (TUIs). Designed to work seamlessly with the [Charm.sh](https://charm.sh) ecosystem (Bubble Tea, Lip Gloss).

## Features

- **Zero External Assets** - Everything rendered using Unicode (Braille patterns `⣿` and Block characters `█`)
- **Responsive** - Charts auto-scale with terminal window resizes
- **Declarative API** - Pass data, call `.View()`, done
- **Cyberpunk Aesthetics** - Neon Cyan/Purple on dark backgrounds (fully customizable)
- **Bubble Tea Compatible** - All components implement the `tea.Model` interface

## Installation

```bash
go get github.com/yourusername/chartgo
```

## Quick Start

```go
package main

import (
    "chartgo/components"
    tea "github.com/charmbracelet/bubbletea"
)

func main() {
    // Create a simple line chart
    data := []float64{10, 25, 15, 40, 30, 55, 45}
    chart := components.NewLineChart(data).
        SetWidth(40).
        SetHeight(10).
        SetTitle("My Chart")
    
    // Render it
    fmt.Println(chart.View())
}
```

## Components

### KPI Card

Display a single metric with a title and value.

```go
kpi := components.NewKPICard("CPU Usage", "85%").
    SetWidth(20)

fmt.Println(kpi.View())
```

Output:
```
╭──────────────────╮
│    CPU Usage     │
│       85%        │
╰──────────────────╯
```

### Line Chart

High-resolution plotting using Braille dots for time-series data.

```go
data := []float64{10, 25, 15, 40, 30, 55, 45, 60, 50, 70}
chart := components.NewLineChart(data).
    SetWidth(40).
    SetHeight(8).
    SetTitle("Server Response Time")

fmt.Println(chart.View())
```

The line chart uses Braille characters for 2x4 sub-pixel resolution per terminal character, providing smooth curves.

### Bar Chart

Block character visualization for categorical comparisons.

```go
data := []float64{85, 72, 65, 48, 30}
labels := []string{"Chrome", "Node.js", "Docker", "Slack", "VSCode"}

chart := components.NewBarChart(data, labels).
    SetWidth(50).
    SetTitle("Process CPU %")

fmt.Println(chart.View())
```

### Funnel Chart

Centered bar chart for conversion funnels.

```go
data := []float64{1000, 750, 400, 200, 50}
labels := []string{"Visitors", "Signups", "Trials", "Paid", "Enterprise"}

chart := components.NewFunnelChart(data, labels).
    SetWidth(50).
    SetTitle("Conversion Funnel")

fmt.Println(chart.View())
```

### Pie Chart

Legend-first representation using a stacked bar and legend list.

```go
data := []float64{45, 25, 15, 10, 5}
labels := []string{"API", "Database", "Cache", "Auth", "Other"}

chart := components.NewPieChart(data, labels).
    SetWidth(40).
    SetTitle("Request Distribution")

fmt.Println(chart.View())
```

### Scatter Chart

Plot individual data points using Braille rendering.

```go
data := []components.Point{
    {X: 1, Y: 2}, {X: 2, Y: 4}, {X: 3, Y: 3},
    {X: 4, Y: 5}, {X: 5, Y: 4}, {X: 6, Y: 6},
}

chart := components.NewScatterChart(data).
    SetWidth(30).
    SetHeight(10).
    SetTitle("Data Points")

fmt.Println(chart.View())
```

### Bubble Chart

Scatter plot with variable-sized circles representing a third dimension.

```go
data := []components.BubblePoint{
    {X: 1, Y: 3, Size: 10}, {X: 3, Y: 5, Size: 20},
    {X: 5, Y: 2, Size: 15}, {X: 7, Y: 6, Size: 25},
}

chart := components.NewBubbleChart(data).
    SetWidth(30).
    SetHeight(10).
    SetMaxRadius(6).
    SetTitle("Bubble Plot")

fmt.Println(chart.View())
```

### Radar Chart

Spider/web chart for multi-dimensional data comparison.

```go
data := []float64{85, 70, 90, 60, 75}
labels := []string{"Speed", "Power", "Range", "Armor", "Magic"}

chart := components.NewRadarChart(data, labels).
    SetWidth(20).
    SetHeight(10).
    SetTitle("Character Stats")

fmt.Println(chart.View())
```

### Doughnut Chart

Circular chart with a hollow center, similar to pie chart.

```go
data := []float64{40, 30, 20, 10}
labels := []string{"React", "Vue", "Angular", "Svelte"}

chart := components.NewDoughnutChart(data, labels).
    SetWidth(20).
    SetHeight(10).
    SetTitle("Framework Usage")

fmt.Println(chart.View())
```

### Polar Area Chart

Radial chart where segments have equal angles but varying radii.

```go
data := []float64{50, 75, 60, 90, 45}
labels := []string{"Jan", "Feb", "Mar", "Apr", "May"}

chart := components.NewPolarAreaChart(data, labels).
    SetWidth(20).
    SetHeight(10).
    SetTitle("Monthly Sales")

fmt.Println(chart.View())
```

## Bubble Tea Integration

All components implement the `tea.Model` interface for seamless integration with Bubble Tea applications:

```go
type model struct {
    chart *components.LineChart
    data  []float64
}

func (m model) Init() tea.Cmd {
    return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
    switch msg := msg.(type) {
    case tea.KeyMsg:
        if msg.String() == "q" {
            return m, tea.Quit
        }
    case dataMsg:
        m.data = append(m.data[1:], msg.value)
        m.chart.SetData(m.data)
    }
    return m, nil
}

func (m model) View() string {
    return m.chart.View()
}
```

## Customization

### Styling

Use Lip Gloss styles to customize the appearance:

```go
import "github.com/charmbracelet/lipgloss"

customStyle := lipgloss.NewStyle().
    Foreground(lipgloss.Color("#FF6600"))

chart := components.NewLineChart(data).
    SetStyle(customStyle)
```

### Available Methods

All chart components support method chaining:

| Method | Description |
|--------|-------------|
| `SetWidth(int)` | Set the chart width in characters |
| `SetHeight(int)` | Set the chart height (line charts only) |
| `SetTitle(string)` | Set the chart title |
| `SetData([]float64)` | Update the data |
| `SetLabels([]string)` | Set labels (bar/funnel/pie) |
| `SetShowValues(bool)` | Show/hide value labels |
| `SetStyle(lipgloss.Style)` | Custom styling |
| `SetBorderStyle(lipgloss.Style)` | Custom border styling |

## Project Structure

```
chartgo/
├── canvas/          # Braille rendering engine
│   └── canvas.go    # 2x4 pixel grid with Bresenham's algorithm, circle drawing
├── components/      # Chart components
│   ├── kpi.go       # KPI Card
│   ├── linechart.go # Line Chart
│   ├── barchart.go  # Bar Chart
│   ├── funnel.go    # Funnel Chart
│   ├── piechart.go  # Pie Chart
│   ├── scatter.go   # Scatter Chart
│   ├── bubble.go    # Bubble Chart
│   ├── radar.go     # Radar/Spider Chart
│   ├── doughnut.go  # Doughnut Chart
│   └── polararea.go # Polar Area Chart
├── styles/          # Shared Lip Gloss themes
│   └── theme.go     # Cyberpunk color palette
├── utils/           # Math utilities
│   └── math.go      # Min, Max, Scale, polar utilities
└── examples/        # Demo applications
    └── main.go      # Interactive dashboard
```

## Running the Demo

```bash
go run ./examples/
```

Press `q` to quit the demo.

## Technical Details

### Canvas Engine

The canvas uses a 2x4 pixel grid per terminal character, leveraging Unicode Braille patterns (U+2800 to U+28FF) for high-resolution rendering:

- Each terminal character maps to 8 sub-pixels (2 columns × 4 rows)
- Bresenham's line algorithm connects points smoothly
- Bounds checking prevents panics on out-of-range coordinates

### Color Palette

Default cyberpunk theme:
- Cyan: `#00FFFF`
- Purple: `#9D4EDD`
- Magenta: `#FF00FF`
- Neon Green: `#39FF14`
- Pink: `#FF6EC7`

## Dependencies

- [Bubble Tea](https://github.com/charmbracelet/bubbletea) - TUI framework
- [Lip Gloss](https://github.com/charmbracelet/lipgloss) - Styling

## License

MIT
