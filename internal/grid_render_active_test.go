package internal

import (
	"context"
	"image"
	"image/png"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGridRendererActive(t *testing.T) {
	t.Run("visual smokes", func(t *testing.T) {
		ctx := context.Background()

		content, err := os.ReadFile("./testdata/Tower_Of_Evocation.png")
		require.NoError(t, err)

		img, err := ImageFromBytes(ctx, content)
		require.NoError(t, err)

		rgbImg := img.(*image.NRGBA)

		renderer := NewGridRendererActive(GridRendererActiveConfig{
			GridSize: 100,
		})
		require.NoError(t, renderer.RenderGrid(ctx, rgbImg))

		// comment out to visually nspect
		t.Cleanup(func() {
			os.Remove("grid-Tower_Of_Evocation.png")
		})

		fl, err := os.Create("grid-Tower_Of_Evocation.png")
		require.NoError(t, err)
		defer fl.Close()

		require.NoError(t, png.Encode(fl, rgbImg))
	})
}
