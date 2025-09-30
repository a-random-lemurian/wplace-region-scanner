package main

import (
	"encoding/csv"
	"hash/fnv"
	"image"
	"image/color"
	"image/png"
	"os"
	"strconv"

	"github.com/pkg/errors"
	"github.com/spf13/cobra"
)

// A Wplace region visualization attempts to do a 2048x2048 visualization of Wplace regions with a color per region name.

const wplaceRegionVisSize = 512

type WplaceRegionVisualization struct {
	img *image.RGBA
}

func NewWplaceRegionVisualization() (*WplaceRegionVisualization, error) {
	rect := image.Rect(0, 0, wplaceRegionVisSize-1, wplaceRegionVisSize-1)
	img := image.NewRGBA(rect)

	vis := &WplaceRegionVisualization{}
	vis.img = img

	return vis, nil
}

func (wrv *WplaceRegionVisualization) getColorFromName(name string) color.RGBA {
	h := fnv.New32a()
	h.Write([]byte(name))
	v := h.Sum32()

	// Derive RGB from hash
	r := uint8(v >> 16)
	g := uint8(v >> 8)
	b := uint8(v)

	// Full alpha
	return color.RGBA{R: r, G: g, B: b, A: 255}
}

// Add a pixel based on a region name.
func (wrv *WplaceRegionVisualization) AddPixel(name string, p point) {
	color := wrv.getColorFromName(name)

	if image.Pt(p.X, p.Y).In(wrv.img.Bounds()) {
		wrv.img.Set(p.X, p.Y, color)
	}
}

// Get a read-only copy of the final image for writing to PNG
func (wrv *WplaceRegionVisualization) GetImage() image.Image {
	return wrv.img
}

var cmdVisualise = &cobra.Command{
	Hidden: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		return errors.New("this program spells it visualize with a z")
	},
}

var cmdVisualize = &cobra.Command{
	RunE:  runVisualize,
	Use:   "visualize",
	Short: "Visualize the collected data",
}

var dataFile *string
var outFile *string

func getXYfromRecord(record []string) (point, error) {
	xS, yS := record[2], record[3]

	p := point{}

	x, err := strconv.ParseInt(xS, 10, 64)
	if err != nil {
		return p, err
	}
	y, err := strconv.ParseInt(yS, 10, 64)
	if err != nil {
		return p, err
	}

	p.X = int(x)
	p.Y = int(y)

	return p, nil
}

func runVisualize(cmd *cobra.Command, args []string) error {
	log.Info().Msg("starting visualization")

	vis, err := NewWplaceRegionVisualization()
	if err != nil {
		return err
	}

	if dataFile == nil {
		return errors.New("file to read not supplied")
	}
	if outFile == nil {
		return errors.New("file to write output to not supplied")
	}

	// I know we could have done the reading in database.go but I'm too lazy
	// to refactor that, my fault for not making it an interface I guess
	file, err := os.Open(*dataFile)
	if err != nil {
		return err
	}

	log.Trace().Str("file", *dataFile).Msg("opened file")

	csvr := csv.NewReader(file)

	// skip header
	csvr.Read()

	rowsRead := 0

	for {
		rowsRead++
		record, err := csvr.Read()
		if err != nil {
			// io.EOF means end of file
			if err.Error() == "EOF" {
				break
			}
			return err
		}

		point, err := getXYfromRecord(record)
		if err != nil {
			return err
		}
		name := record[5]

		vis.AddPixel(name, point)
	}

	log.Info().Msgf("Read %d pixels", rowsRead)
	
	img := vis.GetImage()
	out, err := os.Create(*outFile)
	png.Encode(out, img)

	return nil
}

func init() {
	f := cmdVisualize.Flags()
	dataFile = f.String("input-file", "wplace_regions.csv", "File to read regions from")
	outFile = f.String("output-file", "wplace512-regions.png", "File to write visualization to")
}
