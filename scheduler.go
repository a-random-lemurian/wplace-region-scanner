package main

import (
	"context"
	"encoding/json"
	"os"
	"sync"
	"time"

	"github.com/rs/zerolog"

	"golang.org/x/sync/semaphore"
)

type scheduler struct {
	apiClient           *WplaceRegionApiClient
	maxOutgoingRequests int64
	log                 *zerolog.Logger
	outputChannel       chan WplacePixelResponse
	stopChannel         chan any
}

type point struct {
	X, Y int
}

func (s *scheduler) checkResume() (int, int) {
	bytes, err := os.ReadFile("resume")
	if err != nil {
		s.log.Error().Err(err).Msg("Failed to check resume file")
		return 0, 0
	}

	var point point
	json.Unmarshal(bytes, &point)

	return point.X, point.Y
}

func (s *scheduler) writeResume(x, y int) {
	file, err := os.Create("resume")
	if err != nil {
		panic(err)
	}

	point := point{x, y}
	pointJson, err := json.Marshal(point)
	if err != nil {
		panic(err)
	}

	_, err = file.Write(pointJson)
	if err != nil {
		panic(err)
	}
}

func (s *scheduler) Run(ctx context.Context) {
	s.log.Info().Msg("starting scheduler to schedule pixel requests")

	estimate := (worldSizeX * worldSizeY) / (regionSize * regionSize)
	s.log.Info().Int("estimate", estimate).Msgf("estimated %d tiles to check", estimate)

	wg := &sync.WaitGroup{}
	sem := semaphore.NewWeighted(s.maxOutgoingRequests)

	maxX := worldSizeX / regionSize
	maxY := worldSizeY / regionSize

	s.log.Info().Msg("Checking resume file")
	initX, initY := s.checkResume()
	s.log.Info().Int("x", initX).Int("y", initY).Msg("Got resume file")

	subCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	progressCh := make(chan PixelCoords)

	go func() {
		defer s.log.Info().Msg("Context is done")
		var lastCoords PixelCoords

		for {
			select {
			case coords := <-progressCh:
				lastCoords = coords // Update last known position
			case <-s.stopChannel:
				cancel()
			case <-subCtx.Done():
				// Write resume file with last known position
				s.writeResume(lastCoords.TileX/regionSize, lastCoords.TileY/regionSize)
				return
			}
		}
	}()

	for x := initX; x < maxX; x++ {
		for y := initY; y < maxY; y++ {
			coords := PixelCoords{
				TileX:  x * regionSize,
				TileY:  y * regionSize,
				PixelX: 0,
				PixelY: 0,
			}

			thisRequestLogger := s.log.With().Stringer("coords", coords).Str("subsystem", "scheduler.httpRequester").Logger()
			thisRequestLogger.Debug().Msg("added request to queue")

			if err := sem.Acquire(subCtx, 1); err != nil {
				if subCtx.Err() != nil {
					thisRequestLogger.Info().Msg("Context cancelled, stopping")
					break
				}
				thisRequestLogger.Error().Err(err).Msg("failed to acquire semaphore")
				continue
			}

			// Send current progress (non-blocking)
			select {
			case progressCh <- coords:
			default:
			}

			wg.Add(1)

			thisRequestCtx := context.Background()
			go s.doPixelRequest(&thisRequestLogger, coords, thisRequestCtx, sem, wg)
		}

		if subCtx.Err() != nil {
			s.log.Info().Msg("Waiting for the last few requests before shutting down")
			break
		}

		// Once we move on past the first resumed X,
		// reset Y to zero to avoid skipping
		// any other tiles.
		initY = 0
	}

	wg.Wait()

	if subCtx.Err() != nil {
		s.log.Info().Msg("All in-flight requests are done. Bye")
	}
}

func (s *scheduler) doPixelRequest(log *zerolog.Logger, coords PixelCoords, ctx context.Context, sem *semaphore.Weighted, wg *sync.WaitGroup) {
	defer wg.Done()
	defer sem.Release(1)

	requestTime := time.Now()
	log.Info().Msgf("Getting pixel")

	resp, err := s.apiClient.getPixel(ctx, coords)
	if err != nil {
		log.Error().Err(err).Stringer("requestTime", time.Since(requestTime)).Msgf("Failed to get pixel")
		return
	}
	if resp == nil {
		log.Warn().Msg("Pixel is nil!")
	}

	log.Info().Stringer("requestTime", time.Since(requestTime)).Msgf("Got pixel")

	resp.coords = coords

	s.outputChannel <- *resp
}
