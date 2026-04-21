package main

import (
	"image/color"
	"log"
	"math"
	"math/rand"

	"github.com/Priyanshu-Gupta2101/raycasting/base"
	"github.com/Priyanshu-Gupta2101/raycasting/common"
	"github.com/Priyanshu-Gupta2101/raycasting/entity"
	"github.com/Priyanshu-Gupta2101/raycasting/game"
	"github.com/aquilax/go-perlin"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

var (
	xOff  = 0.00
	yOff  = 500.00
	noise = perlin.NewPerlin(2, 2, 3, 42)
)

type Game struct {
	world *game.World
}

func KeyPressed() {

}

func (g *Game) Update() error {
	dx, dy := ebiten.CursorPosition()

	particleRaw, ok := g.world.GetFirstEntity("particle")
	if ok {
		if particle, ok := particleRaw.(*entity.Particle); ok {
			// nx := (noise.Noise1D(xOff) + 1) / 2 * float64(common.ScreenWidth/2)
			// ny := (noise.Noise1D(yOff) + 1) / 2 * float64(common.ScreenHeight)

			particle.Pos.X = float64(dx)
			particle.Pos.Y = float64(dy)

			for i := range particle.Rays {
				particle.Rays[i].Pos = particle.Pos
			}

			if ebiten.IsKeyPressed(ebiten.KeyLeft) {
				particle.Rotate(1)
			} else if ebiten.IsKeyPressed(ebiten.KeyRight) {
				particle.Rotate(-1)
			}
		}
	}

	// xOff += 0.005
	// yOff += 0.005

	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {

	for _, entity := range g.world.Entities() {
		entity.Draw(screen)
	}

	boundaries := g.world.GetEntities("boundary")
	particleRaw, ok := g.world.GetFirstEntity("particle")
	if !ok {
		panic("can't find particle")
	}

	particle, ok := particleRaw.(*entity.Particle)
	if !ok {
		panic("particle type casting failed")
	}

	var scene = make([]float32, len(particle.Rays))

	for i, ray := range particle.Rays {
		var closest *base.Point
		record := math.MaxFloat64

		for _, eb := range boundaries {
			boundary, ok := eb.(*entity.Boundary)
			if !ok {
				continue
			}

			pt, ok := ray.Cast(boundary)
			if !ok {
				continue
			}

			dx := pt.X - particle.Pos.X
			dy := pt.Y - particle.Pos.Y
			dist := math.Hypot(dx, dy)

			if dist < record {
				record = dist
				closest = &pt
			}
		}

		if closest != nil {
			scene[i] = float32(record)
			vector.StrokeLine(
				screen,
				float32(particle.Pos.X), float32(particle.Pos.Y),
				float32(closest.X), float32(closest.Y),
				1,
				color.NRGBA{R: 255, G: 255, B: 255, A: 128},
				false,
			)
		} else {
			scene[i] = float32(math.Inf(1))
		}
	}

	w := float32(common.ScreenWidth/2) / float32(len(scene))

	for i, dist := range scene {
		if math.IsInf(float64(dist), 1) {
			continue
		}

		b := uint8(base.Fmap(dist, 0, float32(common.ScreenWidth), 255, 0))

		h := base.Fmap(dist, 0, float32(common.ScreenWidth), float32(common.ScreenHeight), 0)

		col := color.NRGBA{R: b, G: b, B: b, A: 255}

		vector.DrawFilledRect(
			screen,
			float32(i)*w+common.ScreenWidth/2, (float32(common.ScreenHeight)-h)/2,
			w, h,
			col,
			true,
		)
	}

}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return common.ScreenWidth, common.ScreenHeight
}

func main() {

	world := game.NewWorld()

	var entities []entity.Entity

	for i := 0; i < 4; i++ {
		temp := entity.CreateBoundary(
			base.Point{
				X: float64(rand.Intn(common.ScreenWidth / 2)),
				Y: float64(rand.Intn(common.ScreenHeight)),
			},
			base.Point{
				X: float64(rand.Intn(common.ScreenWidth / 2)),
				Y: float64(rand.Intn(common.ScreenHeight)),
			},
		)
		entities = append(entities, temp)
	}

	entities = append(entities, entity.CreateParticle(
		base.Point{
			X: common.ScreenWidth / 2,
			Y: common.ScreenWidth / 2,
		},
	))

	entities = append(entities, entity.CreateBoundary(
		base.Point{
			X: float64(0),
			Y: float64(0),
		},
		base.Point{
			X: float64(common.ScreenWidth / 2),
			Y: float64(0),
		},
	))

	entities = append(entities, entity.CreateBoundary(
		base.Point{
			X: float64(common.ScreenWidth / 2),
			Y: float64(0),
		},
		base.Point{
			X: float64(common.ScreenWidth / 2),
			Y: float64(common.ScreenHeight),
		},
	))

	entities = append(entities, entity.CreateBoundary(
		base.Point{
			X: float64(common.ScreenWidth / 2),
			Y: float64(common.ScreenHeight),
		},
		base.Point{
			X: float64(0),
			Y: float64(common.ScreenHeight),
		},
	))
	entities = append(entities, entity.CreateBoundary(
		base.Point{
			X: float64(0),
			Y: float64(common.ScreenHeight),
		},
		base.Point{
			X: float64(0),
			Y: float64(0),
		},
	))

	world.AddEntities(
		entities...,
	)

	g := &Game{
		world: world,
	}

	ebiten.SetWindowSize(common.ScreenWidth, common.ScreenHeight)
	ebiten.SetWindowTitle("Ssssnake!!!!")

	if err := ebiten.RunGame(g); err != nil {
		log.Fatal(err)
	}
}
