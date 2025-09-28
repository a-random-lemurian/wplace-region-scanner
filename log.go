package main

import (
	"fmt"
	"io"
	"os"
	"time"

	"github.com/rs/zerolog"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func getLogger(cmd *cobra.Command, v *viper.Viper) *zerolog.Logger {
	debug, levelCheckErr := cmd.Flags().GetBool("debug")
	if levelCheckErr != nil {
		debug = false
	}

	minimumLevel := zerolog.InfoLevel
	if debug {
		minimumLevel = zerolog.TraceLevel
	}

	timeFormat := "2006-01-02 15:04:05.000000"

	consoleWriter := zerolog.ConsoleWriter{
		Out:        os.Stderr,
		TimeFormat: timeFormat,
	}

	multiOut := io.MultiWriter(consoleWriter)

	logDirectory := v.GetString("logging.logs_directory")
	if logDirectory != "" {
		timeString := time.Now().Format(timeFormat)
		logFilePath := fmt.Sprintf("%s/wplace-region-scanner-%s.log", logDirectory, timeString)

		err := os.MkdirAll(logDirectory, 0755)
		file, err := os.Create(logFilePath)
		if err == nil {
			multiOut = io.MultiWriter(consoleWriter, file)
		}
	}

	zerolog.TimeFieldFormat = time.RFC3339Nano
	preLog := zerolog.New(multiOut).With().Timestamp().Str("service", "wplace-region-scanner").Logger()
	log := preLog.Level(minimumLevel)

	if levelCheckErr != nil {
		log.Error().Err(levelCheckErr).Msg("Failed to get log level")
	}

	return &log
}
