package pathpattern

import (
	"strings"
	"testing"

	"github.com/llistochek/yandex-music-downloader/internal/ym"
)

func intPtr(v int) *int       { return &v }
func strPtr(v string) *string { return &v }
func idPtr(v string) *ym.ID {
	id := ym.ID(v)
	return &id
}

func fullTrack() *ym.Track {
	return &ym.Track{
		ID:        "53404",
		Title:     strPtr("Smells Like Teen Spirit"),
		Available: true,
		Artists:   []ym.Artist{{ID: idPtr("9262"), Name: strPtr("Nirvana")}},
		Albums: []ym.Album{{
			ID:          idPtr("294912"),
			Title:       strPtr("Nevermind"),
			Version:     strPtr("Super Deluxe Edition"),
			Year:        intPtr(1991),
			ReleaseDate: strPtr("2011-09-27T00:00:00+04:00"),
			Genre:       strPtr("alternative"),
			TrackCount:  intPtr(70),
			Available:   true,
			MetaType:    strPtr("music"),
			Artists:     []ym.Artist{{ID: idPtr("9262"), Name: strPtr("Nirvana")}},
			TrackPosition: &ym.TrackPosition{
				Index:  intPtr(1),
				Volume: intPtr(1),
			},
		}},
	}
}

func TestPrepareGolden(t *testing.T) {
	track := fullTrack()
	tests := []struct {
		name    string
		pattern string
		track   *ym.Track
		unsafe  bool
		want    string
	}{
		{
			name:    "default pattern",
			pattern: DefaultPattern,
			track:   track,
			want:    "Nirvana/Nevermind (Super Deluxe Edition)/1 - Smells Like Teen Spirit",
		},
		{
			name:    "all numeric placeholders and padded numbers",
			pattern: "#number-padded|#number|#year|#album-id|#artist-id|#track-id",
			track:   track,
			want:    "01|1|1991|294912|9262|53404",
		},
		{
			name:    "missing album and artists become None",
			pattern: "#album-artist/#album/#year/#number/#number-padded/#artist-id/#album-id",
			track:   &ym.Track{ID: "1", Title: strPtr("t")},
			want:    "None/None/None/None/None/None/None",
		},
		{
			name:    "year zero is not None",
			pattern: "#year",
			track: &ym.Track{ID: "1", Title: strPtr("t"), Albums: []ym.Album{{
				ID:    idPtr("5"),
				Title: strPtr("a"),
				Year:  intPtr(0),
			}}},
			want: "0",
		},
		{
			name:    "nil track count gives width four",
			pattern: "#number-padded",
			track: &ym.Track{ID: "1", Title: strPtr("t"), Albums: []ym.Album{{
				ID:    idPtr("5"),
				Title: strPtr("a"),
				TrackPosition: &ym.TrackPosition{
					Index: intPtr(1),
				},
			}}},
			want: "0001",
		},
		{
			name:    "safe sanitizing keeps cyrillic and replaces combining marks",
			pattern: "#title",
			track: &ym.Track{
				ID:    "1",
				Title: strPtr("a/b\\c:d*? e\u0301 \u00a0x"),
			},
			want: "a_b_c_d__ e_ _x",
		},
		{
			name:    "unsafe path only replaces slashes",
			pattern: "#title",
			track: &ym.Track{
				ID:    "1",
				Title: strPtr("a/b\\c:d*? e\u0301 \u00a0x"),
			},
			unsafe: true,
			want:   "a_b_c:d*? e\u0301 \u00a0x",
		},
		{
			name:    "leading and trailing spaces",
			pattern: "#title",
			track:   &ym.Track{ID: "1", Title: strPtr(" a ")},
			want:    "_a_",
		},
		{
			name:    "version is appended",
			pattern: "#title",
			track:   &ym.Track{ID: "1", Title: strPtr("T"), Version: strPtr("V")},
			want:    "T (V)",
		},
		{
			name:    "pattern is normalized",
			pattern: "./a//b/",
			track:   &ym.Track{ID: "1", Title: strPtr("T")},
			want:    "a/b",
		},
		{
			name:    "dotdot is preserved",
			pattern: "a/../#title",
			track:   &ym.Track{ID: "1", Title: strPtr("T")},
			want:    "a/../T",
		},
		{
			name:    "absolute pattern",
			pattern: "/abs/#title",
			track:   &ym.Track{ID: "1", Title: strPtr("T")},
			want:    "/abs/T",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := Prepare(test.pattern, test.track, test.unsafe)
			if got != test.want {
				t.Fatalf("Prepare(%q) = %q, want %q", test.pattern, got, test.want)
			}
		})
	}
}

func TestPrepareTruncatesTo250Bytes(t *testing.T) {
	track := &ym.Track{ID: "1", Title: strPtr(strings.Repeat("Ж", 200))}
	got := Prepare("#title", track, false)
	if len([]byte(got)) != 250 {
		t.Fatalf("byte length = %d, want 250", len([]byte(got)))
	}
	if len([]rune(got)) != 125 {
		t.Fatalf("rune length = %d, want 125", len([]rune(got)))
	}
}

func TestNormalize(t *testing.T) {
	tests := map[string]string{
		"a//b":    "a/b",
		"./a":     "a",
		"/a/./b":  "/a/b",
		"../a":    "../a",
		"a/../b":  "a/../b",
		"a/b/":    "a/b",
		"":        ".",
		".":       ".",
		"/":       "/",
		"//":      "//",
		"///a":    "/a",
		"//a//b":  "//a/b",
		"a/.hid":  "a/.hid",
		"a//./b/": "a/b",
	}
	for input, want := range tests {
		if got := Normalize(input); got != want {
			t.Fatalf("Normalize(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestJoinWithDir(t *testing.T) {
	tests := []struct {
		dir      string
		prepared string
		want     string
	}{
		{".", "a/b", "a/b"},
		{"music", "a/b", "music/a/b"},
		{"music/", "a/b", "music/a/b"},
		{"music", "/abs/b", "/abs/b"},
		{"music", "a/../b", "music/a/../b"},
		{"music/../other", "a", "music/../other/a"},
	}
	for _, test := range tests {
		if got := JoinWithDir(test.dir, test.prepared); got != test.want {
			t.Fatalf("JoinWithDir(%q, %q) = %q, want %q", test.dir, test.prepared, got, test.want)
		}
	}
}

func TestParentAndBase(t *testing.T) {
	tests := []struct {
		path       string
		wantParent string
		wantBase   string
	}{
		{"a/b/c", "a/b", "c"},
		{"a", ".", "a"},
		{"/a", "/", "a"},
		{"/", "/", ""},
		{"a/b/../c", "a/b/..", "c"},
	}
	for _, test := range tests {
		if got := Parent(test.path); got != test.wantParent {
			t.Fatalf("Parent(%q) = %q, want %q", test.path, got, test.wantParent)
		}
		if got := Base(test.path); got != test.wantBase {
			t.Fatalf("Base(%q) = %q, want %q", test.path, got, test.wantBase)
		}
	}
}
