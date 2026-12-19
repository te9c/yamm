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

import "testing"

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
