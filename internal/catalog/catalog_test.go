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
	"reflect"
	"testing"
	"uuid"
)

func TestEpisodeItemName(t *testing.T) {
	e := EpisodeItem{42, nil}

	got := e.Name()
	want := "Episode 42"

	if got != want {
		t.Errorf("Name() = %q, want = %q", got, want)
	}
}

func TestSeasonItemName(t *testing.T) {
	e := SeasonItem{55, nil}

	got := e.Name()
	want := "Season 55"

	if got != want {
		t.Errorf("Name() = %q, want %q", got, want)
	}
}

func TestMediaType(t *testing.T) {
	tests := []struct {
		item MediaItem
		want string
	}{
		{EpisodeItem{}, "Episode"},
		{SeasonItem{}, "Season"},
		{SeriesItem{}, "Series"},
		{MovieItem{}, "Movie"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			got := tt.item.Type()

			if got != tt.want {
				t.Errorf("Type() = %q, want %q", got, tt.want)
			}
		})
	}
}

func newMemoryCatalog(t *testing.T) *MemoryCatalog {
	t.Helper()

	const movieUuid = "72840983-A263-4DCF-AE5A-BC028E92E383"
	const seriesUuid = "4CEE6C17-DFDC-4B14-8892-E84ED937A78A"

	movie := MovieItem{"Returns", "very cool movie", 2021, nil}
	episode := EpisodeItem{1, nil}
	season := SeasonItem{1, []EpisodeItem{episode}}
	series := SeriesItem{"Dark", "very dark series", 2020, []SeasonItem{season}}

	ctg := MemoryCatalog{[]MediaEntry{
		MediaEntry{uuid.MustParse(movieUuid), movie},
		MediaEntry{uuid.MustParse(seriesUuid), series},
	}}

	return &ctg
}

func TestMemoryCatalogImport(t *testing.T) {
	ctg := newMemoryCatalog(t)

	newMovie := MovieItem{"new movie", "very cc", 1999, nil}
	_, err := ctg.ImportMedia(newMovie)

	if err != nil {
		t.Fatal(err)
	}
}

func TestMemoryCatalogDelete(t *testing.T) {
	ctg := newMemoryCatalog(t)
	id := ctg.media[0].Id
	oldSize := len(ctg.media)

	if oldSize == 0 {
		t.Fatalf("Default memory catalog must be non-empty")
	}

	err := ctg.DeleteMedia(id)
	if err != nil {
		t.Fatal(err)
	}

	if len(ctg.media) != oldSize-1 {
		t.Fatalf("Expected size after removal: %d, got %d", oldSize-1, len(ctg.media))
	}

	for idx, item := range ctg.media {
		if item.Id == id {
			t.Fatalf("id %q must be removed, but found at position %d", id, idx)
		}
	}
}

func TestMemoryCatalogAllMedia(t *testing.T) {
	ctg := newMemoryCatalog(t)

	allMediaMethod := ctg.AllMedia()
	if !reflect.DeepEqual(ctg.media, allMediaMethod) {
		t.Fatalf("Slices differ. Got: %#v, Expected: %#v", allMediaMethod, ctg.media)
	}
}

func TestMemoryCatalogMedia(t *testing.T) {
	ctg := newMemoryCatalog(t)

	idFirst := ctg.media[0].Id
	nonExistentId := uuid.MustParse("467CA978-4C12-45DF-AF59-9C43C6831AC7")

	item, err := ctg.Media(idFirst)
	if err != nil {
		t.Fatal(err)
	}
	if item.Id != idFirst {
		t.Fatalf("Got %q, Want %q", item.Id, idFirst)
	}

	item, err = ctg.Media(nonExistentId)

	if err == nil {
		t.Fatalf("Expected error")
	}
	if item != nil {
		t.Fatalf("Object is not nil")
	}
}
