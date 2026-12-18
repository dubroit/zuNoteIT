package main

import (
	"encoding/binary"
	"testing"
)

func fakeICO(sizes ...int) []byte {
	hdr := make([]byte, 6, 6+16*len(sizes))
	binary.LittleEndian.PutUint16(hdr[2:], 1)
	binary.LittleEndian.PutUint16(hdr[4:], uint16(len(sizes)))
	dir := make([]byte, 16*len(sizes))
	var body []byte
	off := 6 + 16*len(sizes)
	for i, s := range sizes {
		img := make([]byte, 40+s) // contents do not matter here
		img[0] = 40
		e := dir[16*i:]
		e[0], e[1] = byte(s), byte(s) // 256 wraps to 0, as in real files
		binary.LittleEndian.PutUint32(e[8:], uint32(len(img)))
		binary.LittleEndian.PutUint32(e[12:], uint32(off+len(body)))
		body = append(body, img...)
	}
	return append(append(hdr, dir...), body...)
}

func TestPickFrame(t *testing.T) {
	frames, err := parseICO(fakeICO(16, 20, 24, 32, 48, 64))
	if err != nil || len(frames) != 6 {
		t.Fatalf("parse: %v, %d frames", err, len(frames))
	}
	for want, got := range map[int]int{16: 16, 17: 20, 20: 20, 22: 24, 30: 32, 48: 48, 100: 64} {
		f, ok := pickFrame(frames, want)
		if !ok || f.w != got {
			t.Errorf("want %d: got %d (ok=%v), expected %d", want, f.w, ok, got)
		}
	}
	if _, err := parseICO([]byte("nope")); err == nil {
		t.Error("garbage accepted")
	}
}
