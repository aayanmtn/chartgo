package utils

import "math"

func Min(values []float64) float64 {
        if len(values) == 0 {
                return 0
        }
        min := values[0]
        for _, v := range values[1:] {
                if v < min {
                        min = v
                }
        }
        return min
}

func Max(values []float64) float64 {
        if len(values) == 0 {
                return 0
        }
        max := values[0]
        for _, v := range values[1:] {
                if v > max {
                        max = v
                }
        }
        return max
}

func Sum(values []float64) float64 {
        sum := 0.0
        for _, v := range values {
                sum += v
        }
        return sum
}

func Scale(value, inMin, inMax, outMin, outMax float64) float64 {
        if inMax == inMin {
                return outMin
        }
        return (value-inMin)/(inMax-inMin)*(outMax-outMin) + outMin
}

func Clamp(value, min, max float64) float64 {
        if value < min {
                return min
        }
        if value > max {
                return max
        }
        return value
}

func Round(value float64) int {
        return int(math.Round(value))
}

func MaxInt(a, b int) int {
        if a > b {
                return a
        }
        return b
}

func MinInt(a, b int) int {
        if a < b {
                return a
        }
        return b
}

func MaxStringLen(strs []string) int {
        max := 0
        for _, s := range strs {
                if len(s) > max {
                        max = len(s)
                }
        }
        return max
}

func PolarToCartesian(centerX, centerY, radius, angle float64) (float64, float64) {
        x := centerX + radius*math.Cos(angle)
        y := centerY + radius*math.Sin(angle)
        return x, y
}

func DegreesToRadians(degrees float64) float64 {
        return degrees * math.Pi / 180
}

func Normalize(values []float64) []float64 {
        if len(values) == 0 {
                return values
        }
        maxVal := Max(values)
        if maxVal == 0 {
                return values
        }
        normalized := make([]float64, len(values))
        for i, v := range values {
                normalized[i] = v / maxVal
        }
        return normalized
}
