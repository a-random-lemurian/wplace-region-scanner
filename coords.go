package main

import "fmt"

type PixelCoords struct {
	TileX  int `json:"tileX"`
	PixelX int `json:"pixelX"`
	TileY  int `json:"tileY"`
	PixelY int `json:"pixelY"`
}

func (pxc PixelCoords) String() string {
	return fmt.Sprintf("%d.%d, %d.%d", pxc.TileX, pxc.PixelX, pxc.TileY, pxc.PixelY)
}
