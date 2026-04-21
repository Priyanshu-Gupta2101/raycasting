package entity

import (
	"image/color"
	"math"

	"github.com/Priyanshu-Gupta2101/raycasting/base"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type Particle struct {
	Pos   base.Point
	Rays  []Ray
	Angle float64
}

func (p *Particle) Cast(b *Boundary) (base.Point, bool) {
	panic("unimplemented")
}

func (p *Particle) Draw(screen *ebiten.Image) {
	vector.DrawFilledCircle(
		screen,
		float32(p.Pos.X), float32(p.Pos.Y),
		4,
		color.White,
		false,
	)
}

func (p *Particle) Tag() string {
	return "particle"
}

func (p *Particle) Update() bool {
	return false
}

func CreateParticle(pt base.Point) *Particle {
	var rays []Ray
	for i := 0.0; i < 90; i++ {
		angle := i * math.Pi / 180
		dx := math.Cos(angle)
		dy := math.Sin(angle)
		rays = append(rays, Ray{
			Pos: pt,
			Dir: base.Point{X: dx, Y: dy},
		})
	}
	return &Particle{Rays: rays, Pos: pt, Angle: 0}
}

func (p *Particle) Rotate(delta int) {
	p.Angle += float64(delta) * math.Pi / 180

	for i := 0; i < len(p.Rays); i++ {
		newAngle := p.Angle + float64(i)*math.Pi/180
		dx := math.Cos(newAngle)
		dy := math.Sin(newAngle)
		p.Rays[i].Dir = base.Point{X: dx, Y: dy}
	}
}

func (p *Particle) LookAt(screen *ebiten.Image, wall *Boundary) {
	for _, ray := range p.Rays {
		pt, ok := ray.Cast(wall)
		if !ok {
			continue
		}

		vector.StrokeLine(
			screen,
			float32(p.Pos.X), float32(p.Pos.Y),
			float32(pt.X), float32(pt.Y),
			1,
			color.NRGBA{R: 255, G: 255, B: 255, A: 128},
			false,
		)
	}

}
