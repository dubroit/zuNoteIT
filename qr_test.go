package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func qrToPNG(q *qrCode, scale int, path string) error {
	const quiet = 4
	dim := (q.size + quiet*2) * scale
	img := image.NewGray(image.Rect(0, 0, dim, dim))
	for y := 0; y < dim; y++ {
		for x := 0; x < dim; x++ {
			img.SetGray(x, y, color.Gray{255})
		}
	}
	for my := 0; my < q.size; my++ {
		for mx := 0; mx < q.size; mx++ {
			if !q.modules[my][mx] {
				continue
			}
			for dy := 0; dy < scale; dy++ {
				for dx := 0; dx < scale; dx++ {
					img.SetGray((mx+quiet)*scale+dx, (my+quiet)*scale+dy, color.Gray{0})
				}
			}
		}
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

func TestQRVersionsAndSize(t *testing.T) {
	for n := 1; n <= 213; n += 7 {
		q, err := newQR([]byte(strings.Repeat("a", n)))
		if err != nil {
			t.Fatalf("len %d: %v", n, err)
		}
		if (q.size-17)%4 != 0 || q.size < 21 || q.size > 57 {
			t.Fatalf("len %d: odd size %d", n, q.size)
		}
	}
	if _, err := newQR([]byte(strings.Repeat("a", 400))); err == nil {
		t.Fatal("expected error for oversized input")
	}
}

// Writes PNGs for an external decoder when QR_DUMP is set.
func TestQRDump(t *testing.T) {
	dir := os.Getenv("QR_DUMP")
	if dir == "" {
		t.Skip("QR_DUMP not set")
	}
	_ = os.MkdirAll(dir, 0o755)
	cases := []string{"hi", "http://192.168.1.23:8787/?t=0123456789abcdef0123456789abcdef", "http://10.0.0.5:8787/?t=ffffffffffffffffffffffffffffffff", "http://172.16.254.254:53317/?t=00112233445566778899aabbccddeeff"}
	for n := 1; n <= 213; n += 4 {
		var sb strings.Builder
		for i := 0; i < n; i++ {
			sb.WriteByte(byte('a' + (i*7+n)%26))
		}
		cases = append(cases, sb.String())
	}
	for i, c := range cases {
		q, err := newQR([]byte(c))
		if err != nil {
			t.Fatal(err)
		}
		if err := qrToPNG(q, 8, filepath.Join(dir, fmt.Sprintf("%03d.png", i))); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("%03d.txt", i)), []byte(c), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}
