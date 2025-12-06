package canvas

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
        for i := range pixels {
                pixels[i] = make([]bool, pixelWidth)
        }

        return &Canvas{
                width:  width,
                height: height,
                pixels: pixels,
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

func (c *Canvas) Unset(x, y int) {
        if x < 0 || x >= c.PixelWidth() || y < 0 || y >= c.PixelHeight() {
                return
        }
        c.pixels[y][x] = false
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
                }
        }
}

func (c *Canvas) DrawLine(x0, y0, x1, y1 int) {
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
                c.Set(x0, y0)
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
        x := radius
        y := 0
        err := 0

        for x >= y {
                c.Set(cx+x, cy+y)
                c.Set(cx+y, cy+x)
                c.Set(cx-y, cy+x)
                c.Set(cx-x, cy+y)
                c.Set(cx-x, cy-y)
                c.Set(cx-y, cy-x)
                c.Set(cx+y, cy-x)
                c.Set(cx+x, cy-y)

                y++
                err += 1 + 2*y
                if 2*(err-x)+1 > 0 {
                        x--
                        err += 1 - 2*x
                }
        }
}

func (c *Canvas) FillCircle(cx, cy, radius int) {
        for dy := -radius; dy <= radius; dy++ {
                for dx := -radius; dx <= radius; dx++ {
                        if dx*dx+dy*dy <= radius*radius {
                                c.Set(cx+dx, cy+dy)
                        }
                }
        }
}
