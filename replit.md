# ChartGo

A lightweight, high-performance TUI charting library for Go, designed for the Charm.sh ecosystem.

## Overview

ChartGo provides terminal-based chart components using Unicode Braille patterns and block characters. It integrates with Bubble Tea and Lip Gloss for building interactive CLI dashboards.

## Project Structure

```
chartgo/
├── canvas/          # Braille rendering engine (2x4 pixel grid)
├── components/      # Chart widgets (KPI, Line, Bar, Funnel, Pie)
├── styles/          # Cyberpunk Lip Gloss themes
├── utils/           # Math helpers
└── examples/        # Demo dashboard application
```

## Key Components

- **KPI Card**: Bordered box for single metrics
- **Line Chart**: Braille dot plotting for time-series
- **Bar Chart**: Block character horizontal bars
- **Funnel Chart**: Centered bars for conversions
- **Pie Chart**: Stacked bar with legend
- **Scatter Chart**: Braille dot plotting for X/Y data points
- **Bubble Chart**: Variable-sized circles on X/Y grid
- **Radar Chart**: Spider/web chart for multi-dimensional data
- **Doughnut Chart**: Circular chart with hollow center
- **Polar Area Chart**: Radial segments with varying radius

## Running

```bash
go run ./examples/
```

Press `q` to quit.

## Tech Stack

- Go 1.24+
- Bubble Tea (TUI framework)
- Lip Gloss (styling)
