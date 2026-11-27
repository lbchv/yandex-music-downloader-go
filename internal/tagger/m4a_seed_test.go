package tagger

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"

	"github.com/llistochek/yandex-music-downloader/internal/ym"
)

func buildUnseededM4A() []byte {
	ftyp := makeBox("ftyp", []byte("M4A \x00\x00\x00\x00M4A "))
	buildMoov := func(offset uint32) []byte {
		var stcoBody [12]byte
		binary.BigEndian.PutUint32(stcoBody[4:8], 1)
		binary.BigEndian.PutUint32(stcoBody[8:12], offset)
		stco := makeBox("stco", stcoBody[:])
		stbl := makeBox("stbl", stco)
		minf := makeBox("minf", stbl)
		mdia := makeBox("mdia", minf)
		trak := makeBox("trak", mdia)
		return makeBox("moov", trak)
	}
	moov := buildMoov(0)
	mdatPayloadOffset := len(ftyp) + len(moov) + 8
	moov = buildMoov(uint32(mdatPayloadOffset))
	data := append(ftyp, moov...)
	data = append(data, makeBox("mdat", []byte("AUDIO"))...)
	return data
}

func childBody(t *testing.T, body []byte, typ string) []byte {
	t.Helper()
	children, err := parseChildren(body)
	if err != nil {
		t.Fatal(err)
	}
	index := findChild(children, typ)
	if index < 0 {
		t.Fatalf("missing child %q", typ)
	}
	return children[index].body
}

func TestSeedIlstPatchesChunkOffsets(t *testing.T) {
	path := filepath.Join(t.TempDir(), "untagged.m4a")
	if err := os.WriteFile(path, buildUnseededM4A(), 0o666); err != nil {
		t.Fatal(err)
	}

	meta := Meta{
		Title:   "Title",
		Album:   "Album",
		Artists: []string{"Artist"},
		Comment: "https://music.yandex.ru/album/1/track/2",
		Date:    "2011",
	}
	if err := Write(path, ym.ContainerMP4, meta); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := readTopLevel(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	moovIndex := -1
	mdatIndex := -1
	for i := range boxes {
		switch boxes[i].typ {
		case "moov":
			moovIndex = i
		case "mdat":
			mdatIndex = i
		}
	}
	if moovIndex < 0 || mdatIndex < 0 {
		t.Fatalf("missing moov/mdat: moov=%d mdat=%d", moovIndex, mdatIndex)
	}

	moovBody := data[boxes[moovIndex].bodyOffset : boxes[moovIndex].bodyOffset+int64(boxes[moovIndex].bodySize)]
	udta := childBody(t, moovBody, "udta")
	metaBody := childBody(t, udta, "meta")
	if len(metaBody) < 4 {
		t.Fatal("meta body too short")
	}
	metaChildren := metaBody[4:]
	childBody(t, metaChildren, "hdlr")
	childBody(t, metaChildren, "ilst")

	trak := childBody(t, moovBody, "trak")
	mdia := childBody(t, trak, "mdia")
	minf := childBody(t, mdia, "minf")
	stbl := childBody(t, minf, "stbl")
	stco := childBody(t, stbl, "stco")
	if len(stco) < 12 || binary.BigEndian.Uint32(stco[4:8]) != 1 {
		t.Fatalf("unexpected stco body: %x", stco)
	}
	gotOffset := binary.BigEndian.Uint32(stco[8:12])
	wantOffset := uint32(boxes[mdatIndex].bodyOffset)
	if gotOffset != wantOffset {
		t.Fatalf("stco offset = %d, want %d", gotOffset, wantOffset)
	}
	if string(data[gotOffset:gotOffset+5]) != "AUDIO" {
		t.Fatalf("audio bytes were not preserved at offset %d", gotOffset)
	}
}
