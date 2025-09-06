package entity

import (
	"image/color"

	"github.com/Priyanshu-Gupta2101/raycasting/base"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type Ray struct {
	Pos base.Point
	Dir base.Point
}

func CreateRay(p, d base.Point) *Ray {
	return &Ray{
		Pos: p,
		Dir: d,
	}
}

func (r *Ray) Update() bool {
	return false
}

func (r *Ray) Draw(screen *ebiten.Image) {
	x1 := r.Pos.X
	y1 := r.Pos.Y
	x2 := r.Pos.X + r.Dir.X*50
	y2 := r.Pos.Y + r.Dir.Y*50

	vector.StrokeLine(
		screen,
		float32(x1), float32(y1),
		float32(x2), float32(y2),
		1,
		color.NRGBA{R: 255, G: 255, B: 255, A: 128},
		false,
	)
}

func (r *Ray) Tag() string {
	return "ray"
}

func (r *Ray) LookAt(point base.Point) {
	r.Dir.X = point.X - r.Pos.X
	r.Dir.Y = point.Y - r.Pos.Y
	r.Dir.Normalize()
}

func (r *Ray) Cast(b *Boundary) (base.Point, bool) {
	x1, y1 := float64(b.pointA.X), float64(b.pointA.Y)
	x2, y2 := float64(b.pointB.X), float64(b.pointB.Y)
	x3, y3 := float64(r.Pos.X), float64(r.Pos.Y)
	x4, y4 := x3+float64(r.Dir.X)*1000, y3+float64(r.Dir.Y)*1000

	deno := (x1-x2)*(y3-y4) - (y1-y2)*(x3-x4)
	if deno == 0 {
		return base.Point{}, false
	}

	t := ((x1-x3)*(y3-y4) - (y1-y3)*(x3-x4)) / deno
	u := -(((x1-x2)*(y1-y3) - (y1-y2)*(x1-x3)) / deno)

	if t >= 0 && t <= 1 && u >= 0 {
		pt := base.Point{}
		pt.X = x1 + t*(x2-x1)
		pt.Y = y1 + t*(y2-y1)
		return pt, true
	}

	return base.Point{}, false
}
