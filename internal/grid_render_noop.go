package internal

import (
	"context"
	"image"
)

type NoopGridRendererConfig struct {}

func NewNoopGridRenderer(conf NoopGridRendererConfig) *NoopGridRenderer {
	return &NoopGridRenderer{}
}

type NoopGridRenderer struct {
}

func (g *NoopGridRenderer) RenderGrid(ctx context.Context, img *image.NRGBA) error {
	return nil
}
