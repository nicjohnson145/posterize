package cmd

import (
	"image"
	"os"

	"github.com/nicjohnson145/posterize/config"
	"github.com/nicjohnson145/posterize/internal"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func Root() *cobra.Command {
	rootCmd := &cobra.Command{
		Use:   "posterize PATH_TO_IMAGE",
		Short: "Split image into printable slices",
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			// So we don't print usage messages on execution errors
			cmd.SilenceUsage = true
			// So we dont double report errors
			cmd.SilenceErrors = true
			return config.InitializeConfig(cmd)
		},
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			log := config.InitLogger()
			ctx := cmd.Context()

			// configure the grid renderer
			gridRenderer := internal.NewGridRenderer(internal.GridRendererOpts{
				Enabled:  !viper.GetBool(config.NoGrid),
				GridSize: viper.GetInt(config.GridSize),
			})

			// load the source
			content, err := os.ReadFile(args[0])
			if err != nil {
				log.Err(err).Str("path", args[0]).Msg("error reading input file")
				return err
			}
			contentImage, err := internal.ImageFromBytes(ctx, content)
			if err != nil {
				log.Err(err).Msg("error decoding image")
				return err
			}

			// render a grid on it
			if err := gridRenderer.RenderGrid(ctx, contentImage.(*image.NRGBA)); err != nil {
				log.Err(err).Msg("error rendering grid")
				return err
			}

			return nil
		},
	}
	rootCmd.PersistentFlags().BoolP(config.Debug, "d", false, "Enable debug logging")

	rootCmd.Flags().Float64P(config.MaxImageLongSide, "l", config.DefaultMaxImageLongSide, "The max value in inches that a sub-image should try to occupy, relative to the long side of a piece of paper")
	rootCmd.Flags().Float64P(config.MaxImageShortSide, "s", config.DefaultMaxImageShortSide, "The max value in inches that a sub-image should try to occupy, relative to the short side of a piece of paper")
	rootCmd.Flags().Float64P(config.PixelsPerInch, "p", config.DefaultPixelsPerInch, "The number of pixels per inch the source image has")
	rootCmd.Flags().StringP(config.OutputPrefix, "o", config.DefaultOutputPrefix, "The prefix each sub image should get when written out")

	rootCmd.Flags().Bool(config.NoGrid, config.DefaultNoGrid, "Disable drawing a grid over the image before slicing")
	rootCmd.Flags().Int(config.GridSize, config.DefaultGridSize, "Size of grid squares, in pixels")

	rootCmd.AddCommand(
		versionCmd(),
	)

	return rootCmd
}
