package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"sync"
)

type WplaceRegionDatabase struct {
	csvWr   *csv.Writer
	csvWrMu sync.Mutex
	file    *os.File
}

func NewWplaceRegionDatabase(filename string) (*WplaceRegionDatabase, error) {
	db := &WplaceRegionDatabase{}

	var file *os.File

	isNew := true

	if _, err := os.Stat(filename); os.IsNotExist(err) {
		file, err = os.Create(filename)
		if err != nil {
			return nil, err
		}
	} else {
		file, err = os.OpenFile(filename, os.O_WRONLY|os.O_APPEND, 0644)
		if err != nil {
			return nil, err
		}
		isNew = false
	}

	db.file = file
	db.csvWr = csv.NewWriter(file)

	if isNew {
		db.writeHeader()
	}

	return db, nil
}

// Add a Close method
func (db *WplaceRegionDatabase) Close() error {
	if db.csvWr != nil {
		db.csvWr.Flush()
	}
	if db.file != nil {
		return db.file.Close()
	}
	return nil
}
func (db *WplaceRegionDatabase) writeHeader() {
	db.csvWr.Write([]string{"tileX", "tileY", "regionX", "regionY", "wplaceRegionId", "cityRegionName", "cityRegionNumber", "rawJson"})
}

func (db *WplaceRegionDatabase) writeRow(resp *WplacePixelResponse) error {
	db.csvWrMu.Lock()
	defer db.csvWrMu.Unlock()

	rawJson, err := json.Marshal(resp.pixel)
	if err != nil {
		return err
	}

	record := []string{
		fmt.Sprint(resp.coords.TileX),
		fmt.Sprint(resp.coords.TileY),
		fmt.Sprint(resp.coords.TileX / regionSize),
		fmt.Sprint(resp.coords.TileY / regionSize),
		fmt.Sprint(resp.pixel.Region.Id),
		resp.pixel.Region.Name,
		fmt.Sprint(resp.pixel.Region.Number),
		string(rawJson),
	}

	err = db.csvWr.Write(record)
	if err != nil {
		return err
	}

	db.csvWr.Flush()

	return nil
}
