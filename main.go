package main

import (
	"context"
	"os"
	"os/signal"

	utls "github.com/refraction-networking/utls"
	"github.com/rs/zerolog"

	"github.com/carlmjohnson/versioninfo"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"golang.org/x/time/rate"
)

const worldSizeX = 2048
const worldSizeY = 2048
const regionSize = 4

var log *zerolog.Logger
var gv *viper.Viper

var cmdRoot = &cobra.Command{
	Use:     "wplace-region-scanner",
	Version: versioninfo.Short(),
	PersistentPreRunE: rootRun,
}

func rootRun(cmd *cobra.Command, args []string) error {
	config, err := cmd.Flags().GetString("config")
	if err != nil {
		return err
	}

	v := viper.New()
	v.AddConfigPath(".")
	v.SetConfigFile(config)
	err = v.ReadInConfig()
	if err != nil {
		return err
	}

	gv = v

	log = getLogger(cmd, gv)
	log.Trace().Msg("Loaded configuration file.")

	return nil
}

var cmdStart = &cobra.Command{
	RunE:  runStart,
	Use:   "start",
	Short: "Start the scanner",
}

func init() {
	cmdRoot.AddCommand(cmdStart, cmdVisualize, cmdVisualise)

	crF := cmdRoot.PersistentFlags()
	crF.StringP("config", "c", "config.yml", "Path to configuration file")
	crF.Bool("debug", false, "Print additional debugging and trace information")

	csF := cmdStart.PersistentFlags()
	csF.Bool("stitch-tiles", true, "Stitch scraped tiles into one coherent image")
}

func main() {
	cmdRoot.Execute()
}

func runStart(cmd *cobra.Command, args []string) error {
	rate := rate.NewLimiter(2, 1)

	client, err := newUTLSClient(utls.HelloFirefox_Auto, log)
	if err != nil {
		panic(err)
	}

	ch := make(chan WplacePixelResponse)

	apiClientLogger := log.With().Str("subsystem", "wplace-http").Logger()
	schedulerLogger := log.With().Str("subsystem", "scheduler").Logger()

	apiClient := &WplaceRegionApiClient{
		rate:   rate,
		client: client,
		log:    &apiClientLogger,
	}

	scheduler := &scheduler{
		apiClient:           apiClient,
		maxOutgoingRequests: 4,
		outputChannel:       ch,
		stopChannel:         make(chan any),
		log:                 &schedulerLogger,
	}

	rootCtx := context.Background()
	ctx, cancel := context.WithCancel(rootCtx)
	defer cancel()

	osSignalCh := make(chan os.Signal, 1)
	signal.Notify(osSignalCh, os.Interrupt)
	go func() {
		for sig := range osSignalCh {
			log.Info().Msgf("Got signal %s", sig)
			log.Info().Msg("Creating resume file...")
			scheduler.stopChannel <- 0
		}
	}()

	db, err := NewWplaceRegionDatabase("wplace_regions.csv")
	if err != nil {
		panic(err)
	}

	go func() {
		for resp := range ch {
			err := db.writeRow(&resp)
			if err != nil {
				log.Error().Err(err).Msgf("Failed to write pixel info for %s", resp.coords)
			}
		}
	}()

	scheduler.Run(ctx)

	return nil
}
