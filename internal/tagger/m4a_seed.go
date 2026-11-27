package tagger

import (
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// The functions in this file implement the only feature tunetag/mp4
// v0.2.3 lacks: creating an empty udta/meta/ilst chain when a
// downloaded M4A has no iTunes metadata at all. The file is rewritten
// atomically and stco/co64 offsets are patched when moov precedes
// mdat. Files that already have ilst are left byte-for-byte untouched.

type topBox struct {
	typ        string
	size       uint64
	headerSize uint64
	start      int64
	bodyOffset int64
	bodySize   uint64
}

type childBox struct {
	typ  string
	body []byte
}

type m4aLayout struct {
	boxes      []topBox
	moovIndex  int
	moovBody   []byte
	hasIlst    bool
	fragmented bool
}

func ensureIlst(path string) error {
	layout, file, err := inspectM4A(path)
	if err != nil {
		return err
	}
	defer func() { _ = file.Close() }()
	if layout.hasIlst {
		return nil
	}
	if layout.fragmented {
		return fmt.Errorf("mp4: fragmented MP4 (mvex/moof) is not supported")
	}

	newMoov, err := addIlst(layout.moovBody)
	if err != nil {
		_ = file.Close()
		return err
	}
	delta := int64(len(newMoov) - len(layout.moovBody))
	mdatBeforeMoov := false
	mdatAfterMoov := false
	for i := range layout.boxes {
		if layout.boxes[i].typ != "mdat" {
			continue
		}
		if i < layout.moovIndex {
			mdatBeforeMoov = true
		} else {
			mdatAfterMoov = true
		}
	}
	if mdatBeforeMoov && mdatAfterMoov && delta != 0 {
		_ = file.Close()
		return fmt.Errorf("mp4: mixed mdat layout around moov is not supported")
	}
	if mdatAfterMoov && delta != 0 {
		if err := patchChunkOffsets(newMoov, delta); err != nil {
			_ = file.Close()
			return err
		}
	}
	return writeSeededFile(path, file, layout, newMoov)
}

func inspectM4A(path string) (*m4aLayout, *os.File, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, nil, err
	}
	info, err := file.Stat()
	if err != nil {
		_ = file.Close()
		return nil, nil, err
	}
	boxes, err := readTopLevel(file, info.Size())
	if err != nil {
		_ = file.Close()
		return nil, nil, err
	}
	moovIndex := -1
	for i := range boxes {
		if boxes[i].typ == "moov" {
			moovIndex = i
			break
		}
	}
	if moovIndex < 0 {
		_ = file.Close()
		return nil, nil, fmt.Errorf("mp4: missing moov box")
	}
	moovBody := make([]byte, boxes[moovIndex].bodySize)
	if _, err := file.ReadAt(moovBody, boxes[moovIndex].bodyOffset); err != nil {
		_ = file.Close()
		return nil, nil, err
	}
	children, err := parseChildren(moovBody)
	if err != nil {
		_ = file.Close()
		return nil, nil, err
	}
	layout := &m4aLayout{
		boxes:     boxes,
		moovIndex: moovIndex,
		moovBody:  moovBody,
	}
	if findChild(children, "mvex") >= 0 {
		layout.fragmented = true
	}
	layout.hasIlst = hasIlst(children)
	return layout, file, nil
}

func hasIlst(moovChildren []childBox) bool {
	udtaIndex := findChild(moovChildren, "udta")
	if udtaIndex < 0 {
		return false
	}
	udtaChildren, err := parseChildren(moovChildren[udtaIndex].body)
	if err != nil {
		return false
	}
	metaIndex := findChild(udtaChildren, "meta")
	if metaIndex < 0 || len(udtaChildren[metaIndex].body) < 4 {
		return false
	}
	metaChildren, err := parseChildren(udtaChildren[metaIndex].body[4:])
	if err != nil {
		return false
	}
	return findChild(metaChildren, "ilst") >= 0
}

func addIlst(moovBody []byte) ([]byte, error) {
	children, err := parseChildren(moovBody)
	if err != nil {
		return nil, err
	}
	udtaIndex := findChild(children, "udta")
	if udtaIndex < 0 {
		children = append(children, childBox{typ: "udta", body: makeBox("meta", newMetaBody())})
		return encodeChildren(children), nil
	}

	udtaChildren, err := parseChildren(children[udtaIndex].body)
	if err != nil {
		return nil, err
	}
	metaIndex := findChild(udtaChildren, "meta")
	if metaIndex < 0 {
		udtaChildren = append(udtaChildren, childBox{typ: "meta", body: newMetaBody()})
	} else {
		metaBody := udtaChildren[metaIndex].body
		if len(metaBody) < 4 {
			return nil, fmt.Errorf("mp4: meta body too short")
		}
		metaChildren, err := parseChildren(metaBody[4:])
		if err != nil {
			return nil, err
		}
		if findChild(metaChildren, "hdlr") < 0 {
			metaChildren = append([]childBox{{typ: "hdlr", body: hdlrBody()}}, metaChildren...)
		}
		if findChild(metaChildren, "ilst") < 0 {
			metaChildren = append(metaChildren, childBox{typ: "ilst"})
		}
		rebuilt := make([]byte, 4, 4+len(metaBody))
		copy(rebuilt, metaBody[:4])
		rebuilt = append(rebuilt, encodeChildren(metaChildren)...)
		udtaChildren[metaIndex] = childBox{typ: "meta", body: rebuilt}
	}
	children[udtaIndex] = childBox{typ: "udta", body: encodeChildren(udtaChildren)}
	return encodeChildren(children), nil
}

func newMetaBody() []byte {
	body := make([]byte, 4)
	body = append(body, makeBox("hdlr", hdlrBody())...)
	body = append(body, makeBox("ilst", nil)...)
	return body
}

func hdlrBody() []byte {
	body := make([]byte, 25)
	copy(body[8:12], []byte("mdir"))
	return body
}

func readTopLevel(r io.ReaderAt, fileSize int64) ([]topBox, error) {
	var boxes []topBox
	pos := int64(0)
	for pos < fileSize {
		if fileSize-pos < 8 {
			buf := make([]byte, fileSize-pos)
			_, _ = r.ReadAt(buf, pos)
			if allZero(buf) {
				break
			}
			return nil, fmt.Errorf("mp4: truncated box header at %d", pos)
		}
		var header [8]byte
		if _, err := r.ReadAt(header[:], pos); err != nil {
			return nil, err
		}
		size32 := binary.BigEndian.Uint32(header[0:4])
		typ := string(header[4:8])
		headerSize := uint64(8)
		var size uint64
		switch size32 {
		case 0:
			size = uint64(fileSize - pos)
		case 1:
			if fileSize-pos < 16 {
				return nil, fmt.Errorf("mp4: truncated largesize header at %d", pos)
			}
			var extra [8]byte
			if _, err := r.ReadAt(extra[:], pos+8); err != nil {
				return nil, err
			}
			size = binary.BigEndian.Uint64(extra[:])
			headerSize = 16
		default:
			size = uint64(size32)
		}
		if size < headerSize || int64(size) > fileSize-pos {
			return nil, fmt.Errorf("mp4: box %q size %d out of range", typ, size)
		}
		boxes = append(boxes, topBox{
			typ:        typ,
			size:       size,
			headerSize: headerSize,
			start:      pos,
			bodyOffset: pos + int64(headerSize),
			bodySize:   size - headerSize,
		})
		pos += int64(size)
	}
	return boxes, nil
}

func parseChildren(body []byte) ([]childBox, error) {
	var children []childBox
	pos := 0
	for pos < len(body) {
		if len(body)-pos < 8 {
			if allZero(body[pos:]) {
				break
			}
			return nil, fmt.Errorf("mp4: child header truncated at %d", pos)
		}
		size32 := binary.BigEndian.Uint32(body[pos : pos+4])
		typ := string(body[pos+4 : pos+8])
		if size32 == 0 {
			if allZero(body[pos:]) {
				break
			}
			return nil, fmt.Errorf("mp4: unexpected zero-size child at %d", pos)
		}
		if size32 == 1 {
			return nil, fmt.Errorf("mp4: 64-bit child box %q is not supported", typ)
		}
		size := int(size32)
		if size < 8 || size > len(body)-pos {
			return nil, fmt.Errorf("mp4: child %q size %d out of range", typ, size)
		}
		children = append(children, childBox{typ: typ, body: body[pos+8 : pos+size]})
		pos += size
	}
	return children, nil
}

func encodeChildren(children []childBox) []byte {
	var out []byte
	for _, child := range children {
		out = append(out, makeBox(child.typ, child.body)...)
	}
	return out
}

func makeBox(typ string, body []byte) []byte {
	box := make([]byte, 8+len(body))
	binary.BigEndian.PutUint32(box[0:4], uint32(8+len(body)))
	copy(box[4:8], typ)
	copy(box[8:], body)
	return box
}

func findChild(children []childBox, typ string) int {
	for i := range children {
		if children[i].typ == typ {
			return i
		}
	}
	return -1
}

func allZero(data []byte) bool {
	for _, value := range data {
		if value != 0 {
			return false
		}
	}
	return true
}

func patchChunkOffsets(moovBody []byte, delta int64) error {
	return patchChildren(moovBody, delta)
}

func patchChildren(body []byte, delta int64) error {
	children, err := parseChildren(body)
	if err != nil {
		return err
	}
	for i := range children {
		switch children[i].typ {
		case "stco":
			if err := patchSTCO(children[i].body, delta); err != nil {
				return err
			}
		case "co64":
			if err := patchCO64(children[i].body, delta); err != nil {
				return err
			}
		case "meta":
			if len(children[i].body) < 4 {
				return fmt.Errorf("mp4: meta body too short")
			}
			if err := patchChildren(children[i].body[4:], delta); err != nil {
				return err
			}
		case "trak", "mdia", "minf", "stbl", "edts", "dinf", "udta":
			if err := patchChildren(children[i].body, delta); err != nil {
				return err
			}
		}
	}
	return nil
}

func patchSTCO(body []byte, delta int64) error {
	if len(body) < 8 {
		return fmt.Errorf("mp4: stco body too short")
	}
	count := binary.BigEndian.Uint32(body[4:8])
	if uint64(len(body)) < 8+uint64(count)*4 {
		return fmt.Errorf("mp4: stco truncated")
	}
	for i := uint32(0); i < count; i++ {
		offset := 8 + int(i)*4
		value := int64(binary.BigEndian.Uint32(body[offset : offset+4]))
		patched := value + delta
		if patched < 0 || patched > 1<<32-1 {
			return fmt.Errorf("mp4: stco offset overflow after seeding")
		}
		binary.BigEndian.PutUint32(body[offset:offset+4], uint32(patched))
	}
	return nil
}

func patchCO64(body []byte, delta int64) error {
	if len(body) < 8 {
		return fmt.Errorf("mp4: co64 body too short")
	}
	count := binary.BigEndian.Uint32(body[4:8])
	if uint64(len(body)) < 8+uint64(count)*8 {
		return fmt.Errorf("mp4: co64 truncated")
	}
	for i := uint32(0); i < count; i++ {
		offset := 8 + int(i)*8
		value := int64(binary.BigEndian.Uint64(body[offset : offset+8]))
		patched := value + delta
		if patched < 0 {
			return fmt.Errorf("mp4: co64 offset underflow after seeding")
		}
		binary.BigEndian.PutUint64(body[offset:offset+8], uint64(patched))
	}
	return nil
}

func writeSeededFile(path string, file *os.File, layout *m4aLayout, newMoov []byte) (err error) {
	info, err := file.Stat()
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".ymd-m4a-seed-*.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	cleanup := func() {
		_ = tmp.Close()
		_ = os.Remove(tmpPath)
	}

	for i, box := range layout.boxes {
		if i == layout.moovIndex {
			if err := writeBoxTo(tmp, "moov", newMoov); err != nil {
				cleanup()
				return err
			}
			continue
		}
		if _, err := io.Copy(tmp, io.NewSectionReader(file, box.start, int64(box.size))); err != nil {
			cleanup()
			return err
		}
	}
	if err := tmp.Sync(); err != nil {
		cleanup()
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}
	_ = os.Chmod(tmpPath, info.Mode().Perm())
	// Windows refuses to rename over a file that is still open.
	_ = file.Close()
	if err := os.Rename(tmpPath, path); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}
	return nil
}

func writeBoxTo(w io.Writer, typ string, body []byte) error {
	var header [8]byte
	binary.BigEndian.PutUint32(header[0:4], uint32(8+len(body)))
	copy(header[4:8], typ)
	if _, err := w.Write(header[:]); err != nil {
		return err
	}
	_, err := w.Write(body)
	return err
}
