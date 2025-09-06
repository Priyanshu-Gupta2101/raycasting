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

func (g *Game) Update() error {

	particleRaw, ok := g.world.GetFirstEntity("particle")
	if ok {
		if particle, ok := particleRaw.(*entity.Particle); ok {
			nx := (noise.Noise1D(xOff) + 1) / 2 * float64(common.ScreenWidth)
			ny := (noise.Noise1D(yOff) + 1) / 2 * float64(common.ScreenHeight)

			particle.Pos.X = nx
			particle.Pos.Y = ny

			for i := range particle.Rays {
				particle.Rays[i].Pos = particle.Pos
			}
		}
	}

	xOff += 0.005
	yOff += 0.005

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

	for _, ray := range particle.Rays {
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
			vector.StrokeLine(
				screen,
				float32(particle.Pos.X), float32(particle.Pos.Y),
				float32(closest.X), float32(closest.Y),
				1,
				color.NRGBA{R: 255, G: 255, B: 255, A: 128},
				false,
			)
		}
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
				X: float64(rand.Intn(common.ScreenWidth)),
				Y: float64(rand.Intn(common.ScreenHeight)),
			},
			base.Point{
				X: float64(rand.Intn(common.ScreenWidth)),
				Y: float64(rand.Intn(common.ScreenHeight)),
			},
		)
		entities = append(entities, temp)
	}

	particle := entity.CreateParticle(
		base.Point{
			X: common.ScreenWidth / 2,
			Y: common.ScreenWidth / 2,
		},
	)

	entities = append(entities, particle)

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
