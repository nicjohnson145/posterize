package internal

import (
	"context"
	"image"
	"image/color"
	"math"
)

type GridRendererConfig struct {
	GridSize      int
	//LineThickness int
}

func NewGridRenderer(conf GridRendererConfig) *GridRenderer {
	return &GridRenderer{
		gridSize:      conf.GridSize,
		//lineThickness: conf.LineThickness,
	}
}

type GridRenderer struct {
	gridSize      int
	//lineThickness int
}

func (g *GridRenderer) RenderGrid(ctx context.Context, img *image.NRGBA) error {
	if g.gridSize == 0 {
		return nil
	}

	width := img.Bounds().Dx()
	height := img.Bounds().Dy()

	// start the grid in the center, mimicing what procreate does
	centerX := int(math.Floor(float64(width) / 2))
	centerY := int(math.Floor(float64(height) / 2))

	// TO(maybe)DO: configurable color?
	gridColor := color.RGBA{R: 0, G: 0, B: 0, A: 255}

	// right side vertical
	for x := centerX; x <= width; x += g.gridSize {
		for y := 0; y <= height; y++ {
			img.Set(x, y, gridColor)
		}
	}
	// left side vertical
	for x := centerX; x >= 0; x -= g.gridSize {
		for y := 0; y <= height; y++ {
			img.Set(x, y, gridColor)
		}
	}
	// bottom side horizontal
	for y := centerY; y <= height; y += g.gridSize {
		for x := 0; x <= width; x++ {
			img.Set(x, y, gridColor)
		}
	}
	// top side horizontal
	for y := centerY; y >= 0; y -= g.gridSize {
		for x := 0; x <= width; x++ {
			img.Set(x, y, gridColor)
		}
	}

	return nil
}
