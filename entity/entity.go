package entity

import (
	"github.com/Priyanshu-Gupta2101/raycasting/base"
	"github.com/hajimehoshi/ebiten/v2"
)

type Entity interface {
	Draw(screen *ebiten.Image)
	Update() bool
	Tag() string
	Cast(b *Boundary) (base.Point, bool)
}
