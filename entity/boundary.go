package entity

import (
	"image/color"

	"github.com/Priyanshu-Gupta2101/raycasting/base"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type Boundary struct {
	pointA base.Point
	pointB base.Point
}

func CreateBoundary(pA, pB base.Point) *Boundary {
	return &Boundary{
		pointA: pA,
		pointB: pB,
	}
}

func (b *Boundary) Update() bool {
	return false
}

func (b *Boundary) Draw(screen *ebiten.Image) {
	vector.StrokeLine(screen, float32(b.pointA.X), float32(b.pointA.Y), float32(b.pointB.X), float32(b.pointB.Y), 2, color.RGBA{R: 255, A: 255}, false)
}

func (b *Boundary) Tag() string {
	return "boundary"
}

func (b *Boundary) Cast(btemp *Boundary) (base.Point, bool) {
	return base.Point{}, false
}
