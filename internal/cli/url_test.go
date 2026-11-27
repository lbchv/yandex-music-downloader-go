package cli

import "testing"

func TestParseMusicURL(t *testing.T) {
	tests := []struct {
		raw  string
		kind urlKind
		id   string
	}{
		{"https://music.yandex.ru/artist/208167", urlArtist, "208167"},
		{"https://music.yandex.ru/artist/208167/", urlInvalid, ""},
		{"https://music.yandex.ru/album/294912", urlAlbum, "294912"},
		{"https://music.yandex.ru/album/294912/track/53404", urlTrack, "53404"},
		{"https://music.yandex.ru/track/53404", urlTrack, "53404"},
		{"https://music.yandex.ru/users/owner/playlists/3", urlPlaylist, "3"},
		{"https://music.yandex.ru/playlists/owner/3", urlPlaylist, "owner/3"},
		{"https://music.yandex.ru/album/1/track/2?foo=bar", urlTrack, "2"},
		{"https://music.yandex.ru/nope", urlInvalid, ""},
		{"", urlInvalid, ""},
	}
	for _, test := range tests {
		got := parseMusicURL(test.raw)
		if got.kind != test.kind || got.id != test.id {
			t.Fatalf("parseMusicURL(%q) = {%v, %q}, want {%v, %q}", test.raw, got.kind, got.id, test.kind, test.id)
		}
	}
}
