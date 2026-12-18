package main

import (
	"encoding/binary"
	"errors"
)

// A small reader for .ico files, used to pick the tray icon size that matches
// the screen scale. Kept free of Windows calls so it can be tested anywhere.

type icoFrame struct {
	w, h int
	data []byte // the image exactly as stored (a DIB for the sizes we use)
}

func parseICO(b []byte) ([]icoFrame, error) {
	if len(b) < 6 || binary.LittleEndian.Uint16(b[0:2]) != 0 || binary.LittleEndian.Uint16(b[2:4]) != 1 {
		return nil, errors.New("not an .ico file")
	}
	n := int(binary.LittleEndian.Uint16(b[4:6]))
	if len(b) < 6+16*n {
		return nil, errors.New("truncated .ico directory")
	}
	var out []icoFrame
	for i := 0; i < n; i++ {
		e := b[6+16*i : 6+16*(i+1)]
		w, h := int(e[0]), int(e[1])
		if w == 0 {
			w = 256
		}
		if h == 0 {
			h = 256
		}
		size := int(binary.LittleEndian.Uint32(e[8:12]))
		off := int(binary.LittleEndian.Uint32(e[12:16]))
		if off < 0 || size <= 0 || off+size > len(b) {
			return nil, errors.New("bad .ico entry")
		}
		out = append(out, icoFrame{w: w, h: h, data: b[off : off+size]})
	}
	return out, nil
}

func isPNG(d []byte) bool {
	return len(d) > 4 && d[0] == 0x89 && d[1] == 'P' && d[2] == 'N' && d[3] == 'G'
}

// pickFrame returns the smallest uncompressed (DIB) frame that is at least
// want pixels wide, or the largest one if none is big enough.
func pickFrame(frames []icoFrame, want int) (icoFrame, bool) {
	var best icoFrame
	found := false
	for _, f := range frames {
		if isPNG(f.data) {
			continue
		}
		switch {
		case !found:
			best, found = f, true
		case best.w < want && f.w > best.w:
			best = f
		case f.w >= want && f.w < best.w:
			best = f
		}
	}
	return best, found
}
