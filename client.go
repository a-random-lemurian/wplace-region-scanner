package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"golang.org/x/time/rate"

	"github.com/pkg/errors"
	"github.com/rs/zerolog"
)

type WplaceRegionApiClient struct {
	rate   *rate.Limiter
	client *http.Client
	log    *zerolog.Logger
}

type WplacePixelResponse struct {
	pixel  WplacePixel
	resp   *http.Response
	req    *http.Request
	coords PixelCoords
}

func makeApiUrl(coords PixelCoords) string {
	return fmt.Sprintf("https://backend.wplace.live/s0/pixel/%d/%d?x=%d&y=%d", coords.TileX, coords.TileY, coords.PixelX, coords.PixelY)
}

func addBrowserHeaders(req *http.Request) {
	req.Header.Set("Host", "backend.wplace.live")
	req.Header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64; rv:139.0) Gecko/20100101 Firefox/139.0")
	req.Header.Set("Accept", "*/*")
	req.Header.Set("Accept-Language", "en-US,en;q=0.5")
	req.Header.Set("Referer", "https://wplace.live/")
	req.Header.Set("Origin", "https://wplace.live")
	req.Header.Set("Sec-Fetch-Dest", "empty")
	req.Header.Set("Sec-Fetch-Mode", "cors")
	req.Header.Set("Sec-Fetch-Site", "same-site")
	req.Header.Set("Priority", "u=0")
	req.Header.Set("TE", "trailers")
}

// Make a request to Wplace to get the pixel.
// Processing the data is handled by getPixel.
func (wrs *WplaceRegionApiClient) makeRequest(ctx context.Context, url string) (*WplacePixelResponse, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, errors.Wrap(err, "creating request")
	}

	addBrowserHeaders(req)

	wpResp := &WplacePixelResponse{
		req: req,
	}

	err = wrs.rate.Wait(ctx)
	if err != nil {
		return wpResp, errors.Wrap(err, "ratelimit error")
	}

	requestTime := time.Now()
	wrs.log.Debug().Str("url", url).Msgf("Making GET request")

	resp, err := wrs.client.Do(req)

	wrs.log.Debug().Stringer("requestTime", time.Since(requestTime)).Str("url", url).Msgf("Made request")

	wpResp.resp = resp

	if err != nil {
		return wpResp, errors.Wrap(err, "doing request")
	}
	if resp.StatusCode != 200 {
		return wpResp, errors.Wrapf(err, "not ok - %s", resp.Status)
	}

	return wpResp, nil
}

func (wrs *WplaceRegionApiClient) getPixel(ctx context.Context, coords PixelCoords) (*WplacePixelResponse, error) {
	url := makeApiUrl(coords)
	resp, err := wrs.makeRequest(ctx, url)
	if err != nil {
		return resp, errors.Wrapf(err, "requesting pixel %s", coords)
	}

	raw, err := io.ReadAll(resp.resp.Body)
	if err != nil {
		return resp, errors.Wrap(err, "parsing body of response")
	}
	defer resp.resp.Body.Close() // Ensure body is closed

	var px WplacePixel
	err = json.Unmarshal(raw, &px)
	if err != nil {
		fmt.Printf("%s", raw)
		return resp, errors.Wrap(err, "parsing JSON data")
	}

	resp.pixel = px

	return resp, nil
}
