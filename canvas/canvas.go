package canvas

import (
	"github.com/charmbracelet/lipgloss"

	"chartgo/styles"
)

const (
	brailleBase = 0x2800
)

var brailleOffsets = [4][2]int{
	{0x01, 0x08},
	{0x02, 0x10},
	{0x04, 0x20},
	{0x40, 0x80},
}

type Canvas struct {
	width  int
	height int
	pixels [][]bool
	colors [][]int
}

func New(width, height int) *Canvas {
	if width <= 0 {
		width = 1
	}
	if height <= 0 {
		height = 1
	}

	pixelWidth := width * 2
	pixelHeight := height * 4

	pixels := make([][]bool, pixelHeight)
	colors := make([][]int, pixelHeight)
	for i := range pixels {
		pixels[i] = make([]bool, pixelWidth)
		colors[i] = make([]int, pixelWidth)
		for j := range colors[i] {
			colors[i][j] = -1
		}
	}

	return &Canvas{
		width:  width,
		height: height,
		pixels: pixels,
		colors: colors,
	}
}

func (c *Canvas) Width() int {
	return c.width
}

func (c *Canvas) Height() int {
	return c.height
}

func (c *Canvas) PixelWidth() int {
	return c.width * 2
}

func (c *Canvas) PixelHeight() int {
	return c.height * 4
}

func (c *Canvas) Set(x, y int) {
	if x < 0 || x >= c.PixelWidth() || y < 0 || y >= c.PixelHeight() {
		return
	}
	c.pixels[y][x] = true
}

func (c *Canvas) SetWithColor(x, y, colorIndex int) {
	if x < 0 || x >= c.PixelWidth() || y < 0 || y >= c.PixelHeight() {
		return
	}
	c.pixels[y][x] = true
	c.colors[y][x] = colorIndex
}

func (c *Canvas) Unset(x, y int) {
	if x < 0 || x >= c.PixelWidth() || y < 0 || y >= c.PixelHeight() {
		return
	}
	c.pixels[y][x] = false
	c.colors[y][x] = -1
}

func (c *Canvas) Get(x, y int) bool {
	if x < 0 || x >= c.PixelWidth() || y < 0 || y >= c.PixelHeight() {
		return false
	}
	return c.pixels[y][x]
}

func (c *Canvas) Clear() {
	for y := range c.pixels {
		for x := range c.pixels[y] {
			c.pixels[y][x] = false
			c.colors[y][x] = -1
		}
	}
}

func (c *Canvas) DrawLine(x0, y0, x1, y1 int) {
	c.DrawLineWithColor(x0, y0, x1, y1, -1)
}

func (c *Canvas) DrawLineWithColor(x0, y0, x1, y1, colorIndex int) {
	pw := c.PixelWidth()
	ph := c.PixelHeight()

	x0 = clamp(x0, 0, pw-1)
	y0 = clamp(y0, 0, ph-1)
	x1 = clamp(x1, 0, pw-1)
	y1 = clamp(y1, 0, ph-1)

	dx := abs(x1 - x0)
	dy := abs(y1 - y0)
	sx := 1
	if x0 >= x1 {
		sx = -1
	}
	sy := 1
	if y0 >= y1 {
		sy = -1
	}
	err := dx - dy

	maxSteps := dx + dy + 1
	for step := 0; step < maxSteps; step++ {
		if colorIndex >= 0 {
			c.SetWithColor(x0, y0, colorIndex)
		} else {
			c.Set(x0, y0)
		}
		if x0 == x1 && y0 == y1 {
			break
		}
		e2 := 2 * err
		if e2 > -dy {
			err -= dy
			x0 += sx
		}
		if e2 < dx {
			err += dx
			y0 += sy
		}
	}
}

func clamp(v, min, max int) int {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}

func (c *Canvas) Render() string {
	result := ""
	for charY := 0; charY < c.height; charY++ {
		for charX := 0; charX < c.width; charX++ {
			char := c.renderChar(charX, charY)
			result += string(char)
		}
		if charY < c.height-1 {
			result += "\n"
		}
	}
	return result
}

func (c *Canvas) RenderWithColors() string {
	result := ""
	for charY := 0; charY < c.height; charY++ {
		for charX := 0; charX < c.width; charX++ {
			char := c.renderChar(charX, charY)
			colorIdx := c.getDominantColor(charX, charY)
			if colorIdx >= 0 {
				result += styles.BarStyleAt(colorIdx).Render(string(char))
			} else {
				result += styles.LineStyle.Render(string(char))
			}
		}
		if charY < c.height-1 {
			result += "\n"
		}
	}
	return result
}

func (c *Canvas) RenderWithStyle(style lipgloss.Style) string {
	result := ""
	for charY := 0; charY < c.height; charY++ {
		for charX := 0; charX < c.width; charX++ {
			char := c.renderChar(charX, charY)
			result += style.Render(string(char))
		}
		if charY < c.height-1 {
			result += "\n"
		}
	}
	return result
}

func (c *Canvas) getDominantColor(charX, charY int) int {
	pixelX := charX * 2
	pixelY := charY * 4

	colorCounts := make(map[int]int)
	for row := 0; row < 4; row++ {
		for col := 0; col < 2; col++ {
			py := pixelY + row
			px := pixelX + col
			if py < c.PixelHeight() && px < c.PixelWidth() && c.pixels[py][px] {
				colorIdx := c.colors[py][px]
				colorCounts[colorIdx]++
			}
		}
	}

	maxCount := 0
	dominantColor := -1
	for colorIdx, count := range colorCounts {
		if count > maxCount {
			maxCount = count
			dominantColor = colorIdx
		}
	}
	return dominantColor
}

func (c *Canvas) renderChar(charX, charY int) rune {
	pixelX := charX * 2
	pixelY := charY * 4

	code := brailleBase
	for row := 0; row < 4; row++ {
		for col := 0; col < 2; col++ {
			py := pixelY + row
			px := pixelX + col
			if py < c.PixelHeight() && px < c.PixelWidth() && c.pixels[py][px] {
				code += brailleOffsets[row][col]
			}
		}
	}
	return rune(code)
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func (c *Canvas) DrawCircle(cx, cy, radius int) {
	c.DrawCircleWithColor(cx, cy, radius, -1)
}

func (c *Canvas) DrawCircleWithColor(cx, cy, radius, colorIndex int) {
	x := radius
	y := 0
	err := 0

	for x >= y {
		if colorIndex >= 0 {
			c.SetWithColor(cx+x, cy+y, colorIndex)
			c.SetWithColor(cx+y, cy+x, colorIndex)
			c.SetWithColor(cx-y, cy+x, colorIndex)
			c.SetWithColor(cx-x, cy+y, colorIndex)
			c.SetWithColor(cx-x, cy-y, colorIndex)
			c.SetWithColor(cx-y, cy-x, colorIndex)
			c.SetWithColor(cx+y, cy-x, colorIndex)
			c.SetWithColor(cx+x, cy-y, colorIndex)
		} else {
			c.Set(cx+x, cy+y)
			c.Set(cx+y, cy+x)
			c.Set(cx-y, cy+x)
			c.Set(cx-x, cy+y)
			c.Set(cx-x, cy-y)
			c.Set(cx-y, cy-x)
			c.Set(cx+y, cy-x)
			c.Set(cx+x, cy-y)
		}

		y++
		err += 1 + 2*y
		if 2*(err-x)+1 > 0 {
			x--
			err += 1 - 2*x
		}
	}
}

func (c *Canvas) FillCircle(cx, cy, radius int) {
	c.FillCircleWithColor(cx, cy, radius, -1)
}

func (c *Canvas) FillCircleWithColor(cx, cy, radius, colorIndex int) {
	for dy := -radius; dy <= radius; dy++ {
		for dx := -radius; dx <= radius; dx++ {
			if dx*dx+dy*dy <= radius*radius {
				if colorIndex >= 0 {
					c.SetWithColor(cx+dx, cy+dy, colorIndex)
				} else {
					c.Set(cx+dx, cy+dy)
				}
			}
		}
	}
}
