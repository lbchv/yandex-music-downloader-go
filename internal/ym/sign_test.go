package ym

import "testing"

func TestSignFileInfo(t *testing.T) {
	got := SignFileInfo(1700000000, "12345", "lossless")
	want := "A8rhGDs/OL1IOCIm7vYn4rj4ieadMfXvKJn2YoqVtoc"
	if got != want {
		t.Fatalf("SignFileInfo() = %q, want %q", got, want)
	}
}

func TestSignLyrics(t *testing.T) {
	got, err := SignLyrics("12345", 1700000000)
	if err != nil {
		t.Fatal(err)
	}
	want := "Ucx7ny+5EZuyvj1G6+agFdud6MV8nQXkvdrNs95cyEM="
	if got != want {
		t.Fatalf("SignLyrics() = %q, want %q", got, want)
	}
}

func TestSignLyricsStripsAlbumSuffix(t *testing.T) {
	withAlbum, err := SignLyrics("12345:67890", 1700000000)
	if err != nil {
		t.Fatal(err)
	}
	plain, err := SignLyrics("12345", 1700000000)
	if err != nil {
		t.Fatal(err)
	}
	if withAlbum != plain {
		t.Fatalf("album suffix changed the signature: %q != %q", withAlbum, plain)
	}
}

func TestSignLyricsRejectsNonNumericID(t *testing.T) {
	if _, err := SignLyrics("abc", 1700000000); err == nil {
		t.Fatal("expected an error for a non-numeric track id")
	}
}
