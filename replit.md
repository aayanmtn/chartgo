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

## Running

```bash
go run ./examples/
```

Press `q` to quit.

## Tech Stack

- Go 1.24+
- Bubble Tea (TUI framework)
- Lip Gloss (styling)
