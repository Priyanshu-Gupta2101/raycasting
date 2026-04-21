package base

import "math"

var (
	DirUp    = Point{X: 0, Y: -1}
	DirDown  = Point{X: 0, Y: 1}
	DirLeft  = Point{X: -1, Y: 0}
	DirRight = Point{X: 1, Y: 0}
)

type Point struct {
	X, Y float64
}

func (p Point) Equals(point Point) bool {
	return p.X == point.X && p.Y == point.Y
}

func (p *Point) Add(point Point) Point {
	return Point{X: p.X + point.X, Y: p.Y + point.Y}
}

func (p Point) IsCollision(points []Point) bool {
	for _, pts := range points {
		if p.Equals(pts) {
			return true
		}
	}

	return false
}

func (p *Point) Normalize() {
	sz := math.Sqrt(float64(p.X)*float64(p.X) + float64(p.Y)*float64(p.Y))
	p.X /= sz
	p.Y /= sz
}

func Fmap(value, start1, stop1, start2, stop2 float32) float32 {
	return start2 + (stop2-start2)*((value-start1)/(stop1-start1))
}
