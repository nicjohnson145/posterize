package internal

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/png"

	"github.com/rs/zerolog"
)

func ImageFromBytes(ctx context.Context, input []byte) (image.Image, error) {
	log := zerolog.Ctx(ctx)

	log.Debug().Msg("decoding image to determine type")
	_, imgType, err := image.Decode(bytes.NewReader(input))
	if err != nil {
		return nil, fmt.Errorf("error decoding image: %w", err)
	}

	log.Debug().Msgf("decoded as %v", imgType)
	switch imgType {
	case "png":
		return png.Decode(bytes.NewReader(input))
	default:
		return nil, fmt.Errorf("unable to process image type of %v", imgType)
	}
}
