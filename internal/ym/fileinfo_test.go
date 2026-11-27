package ym

import "testing"

func TestFileFormatMapping(t *testing.T) {
	tests := map[string]FileFormat{
		"flac":       {Container: ContainerFLAC, Codec: CodecFLAC},
		"flac-mp4":   {Container: ContainerMP4, Codec: CodecFLAC},
		"mp3":        {Container: ContainerMP3, Codec: CodecMP3},
		"aac":        {Container: ContainerMP4, Codec: CodecAAC},
		"he-aac":     {Container: ContainerMP4, Codec: CodecAAC},
		"aac-mp4":    {Container: ContainerMP4, Codec: CodecAAC},
		"he-aac-mp4": {Container: ContainerMP4, Codec: CodecAAC},
	}
	for codec, want := range tests {
		got, ok := fileFormats[codec]
		if !ok {
			t.Fatalf("codec %q is missing", codec)
		}
		if got != want {
			t.Fatalf("codec %q = %+v, want %+v", codec, got, want)
		}
	}
	if _, ok := fileFormats["unknown"]; ok {
		t.Fatal("unknown codec should not be mapped")
	}
}

func TestCodecNames(t *testing.T) {
	tests := map[Codec]string{CodecFLAC: "FLAC", CodecMP3: "MP3", CodecAAC: "AAC"}
	for codec, want := range tests {
		if got := codec.String(); got != want {
			t.Fatalf("Codec(%d).String() = %q, want %q", codec, got, want)
		}
	}
}
