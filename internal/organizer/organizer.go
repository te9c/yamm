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
package organizer

import "context"

type Workspace struct {
	revision         uint64
	workingStructure Structure
	files            []path
}

type Snapshot struct {
	Revision  uint64
	Structure Structure
}

type path = string

func NewWorkspace(files []path) (*Workspace, error) {
	panic("not implemented")
}

func (w *Workspace) Guess(ctx context.Context) {
	panic("not implemented")
}
func (w *Workspace) Snapshot() Snapshot {
	s := Snapshot{w.revision, w.workingStructure}
	return s
}
func (w *Workspace) Finish() (Structure, error) {
	return w.workingStructure, nil
}
func (w *Workspace) Update(snapshot Snapshot) error {
	panic("not implemented")
}

type Structure struct {
	Groups []Group
	Files  []File
	// Issues []Issue
}

type File struct {
	Path     path
	Included bool
	Item     *MediaItem
}

type MediaKind string

const (
	MovieKind    MediaKind = "Movie"
	SubtitleKind MediaKind = "Subtitle"
	AudioKind    MediaKind = "Audio"
)

type MediaItem struct {
	File *File
	Kind MediaKind
	Name string

	Audios    []MediaItem
	Subtitles []MediaItem

	Language *string // optional
	Edition  *string // optional
}

type GroupKind string

const (
	SeasonGroup  GroupKind = "Season"
	SeriesGroup  GroupKind = "Series"
	EpisodeGroup GroupKind = "Episode"
	MovieGroup   GroupKind = "Movie"
)

type Group struct {
	Name  string
	Kind  GroupKind
	Items []MediaItem

	SeasonNumber *int
	Year         *int
}
