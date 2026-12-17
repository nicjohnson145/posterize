package internal

import (
	"context"
	"image"
)

type GridRenderer interface {
	RenderGrid(ctx context.Context, img *image.NRGBA) error
}

type GridRendererOpts struct {
	Enabled  bool
	GridSize int
}

func NewGridRenderer(opts GridRendererOpts) GridRenderer {
	if !opts.Enabled {
		return NewNoopGridRenderer(NoopGridRendererConfig{})
	}

	return NewGridRendererActive(GridRendererActiveConfig{
		GridSize: opts.GridSize,
	})
}
