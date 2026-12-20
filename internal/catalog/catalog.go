/*
Copyright © 2026 Roman Dordzheev <roman.te9c@gmail.com>

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in
all copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
THE SOFTWARE.
*/
package catalog

import (
	"fmt"
	"slices"
	"uuid"
)

type MediaItemId = uuid.UUID

// media storage is a class that abstracts the file itself. (or perhaps multiple files)
type MediaStorage interface {
}

type MediaItem interface {
	Name() string
	Type() string
}

type MovieItem struct {
	name        string
	description string
	year        int

	data *MediaStorage
}

func (movieItem MovieItem) Name() string {
	return movieItem.name
}
func (movieItem MovieItem) Type() string {
	return "Movie"
}

type EpisodeItem struct {
	number int

	data *MediaStorage
}

func (episodeItem EpisodeItem) Name() string {
	return fmt.Sprintf("Episode %d", episodeItem.number)
}

func (EpisodeItem) Type() string {
	return "Episode"
}

type SeasonItem struct {
	number   int
	episodes []EpisodeItem
}

func (seasonItem SeasonItem) Name() string {
	return fmt.Sprintf("Season %d", seasonItem.number)
}

func (SeasonItem) Type() string {
	return "Season"
}

type SeriesItem struct {
	name        string
	description string
	year        int

	seasons []SeasonItem
}

func (seriesItem SeriesItem) Name() string {
	return seriesItem.name
}

func (SeriesItem) Type() string {
	return "Series"
}

type MediaEntry struct {
	Id   MediaItemId
	Item MediaItem
}

type Catalog interface {
	AllMedia() []MediaEntry
	Media(id MediaItemId) (*MediaEntry, error)
	ImportMedia(request MediaItem) (MediaItemId, error)
	DeleteMedia(id MediaItemId) error
}

// Simple implementation of a catalog that uses RAM as a storage
type MemoryCatalog struct {
	media []MediaEntry
}

func (ctg MemoryCatalog) AllMedia() []MediaEntry {
	return ctg.media
}

func (ctg MemoryCatalog) Media(id MediaItemId) (*MediaEntry, error) {
	for _, entry := range ctg.media {
		if entry.Id == id {
			return &entry, nil
		}
	}
	return nil, fmt.Errorf("No such id %q", id)
}

func (ctg *MemoryCatalog) ImportMedia(request MediaItem) (MediaItemId, error) {
	entry := MediaEntry{uuid.New(), request}
	ctg.media = append(ctg.media, entry)
	return entry.Id, nil
}

func (ctg *MemoryCatalog) DeleteMedia(id MediaItemId) error {
	for idx, entry := range ctg.media {
		if entry.Id == id {
			ctg.media = slices.Delete(ctg.media, idx, idx+1)
			return nil
		}
	}

	return fmt.Errorf("Not found")
}
