package main

// A small, dependency-free QR Code encoder (Model 2, byte mode, error
// correction level M, versions 1-10). That is plenty for a pairing URL.

import (
	"errors"
	"fmt"
	"strings"
)

type qrCode struct {
	size    int
	modules [][]bool
	isFunc  [][]bool
}

// Level M, versions 1..10.
var (
	qrEccPerBlock = [...]int{0, 10, 16, 26, 18, 24, 16, 18, 22, 22, 26}
	qrNumBlocks   = [...]int{0, 1, 1, 1, 2, 2, 4, 4, 4, 5, 5}
	qrAlignPos    = [...][]int{nil, nil, {6, 18}, {6, 22}, {6, 26}, {6, 30}, {6, 34}, {6, 22, 38}, {6, 24, 42}, {6, 26, 46}, {6, 28, 50}}
)

const qrMaxVersion = 10

func qrRawModules(ver int) int {
	n := (16*ver+128)*ver + 64
	if ver >= 2 {
		na := ver/7 + 2
		n -= (25*na-10)*na - 55
		if ver >= 7 {
			n -= 36
		}
	}
	return n
}

func qrDataCodewords(ver int) int {
	return qrRawModules(ver)/8 - qrEccPerBlock[ver]*qrNumBlocks[ver]
}

func newQR(data []byte) (*qrCode, error) {
	ver := 1
	for ; ver <= qrMaxVersion; ver++ {
		ccBits := 8
		if ver >= 10 {
			ccBits = 16
		}
		if 4+ccBits+8*len(data) <= qrDataCodewords(ver)*8 {
			break
		}
	}
	if ver > qrMaxVersion {
		return nil, errors.New("qr: data too long")
	}

	// Bit stream: mode (byte), char count, payload, terminator, padding.
	var bits []bool
	add := func(v uint32, n int) {
		for i := n - 1; i >= 0; i-- {
			bits = append(bits, (v>>uint(i))&1 != 0)
		}
	}
	ccBits := 8
	if ver >= 10 {
		ccBits = 16
	}
	add(0x4, 4)
	add(uint32(len(data)), ccBits)
	for _, b := range data {
		add(uint32(b), 8)
	}
	capBits := qrDataCodewords(ver) * 8
	term := capBits - len(bits)
	if term > 4 {
		term = 4
	}
	add(0, term)
	for len(bits)%8 != 0 {
		bits = append(bits, false)
	}
	for pad := byte(0xEC); len(bits) < capBits; pad ^= 0xEC ^ 0x11 {
		add(uint32(pad), 8)
	}
	codewords := make([]byte, len(bits)/8)
	for i, b := range bits {
		if b {
			codewords[i>>3] |= 1 << uint(7-i&7)
		}
	}

	q := &qrCode{size: ver*4 + 17}
	q.modules = make([][]bool, q.size)
	q.isFunc = make([][]bool, q.size)
	for i := range q.modules {
		q.modules[i] = make([]bool, q.size)
		q.isFunc[i] = make([]bool, q.size)
	}
	q.drawFunctionPatterns(ver)
	q.drawCodewords(qrInterleave(codewords, ver))

	best, bestPenalty := 0, int(^uint(0)>>1)
	for m := 0; m < 8; m++ {
		q.applyMask(m)
		q.drawFormatBits(m)
		if p := q.penalty(); p < bestPenalty {
			best, bestPenalty = m, p
		}
		q.applyMask(m) // XOR again: undo
	}
	q.applyMask(best)
	q.drawFormatBits(best)
	q.isFunc = nil
	return q, nil
}

func (q *qrCode) setFunc(x, y int, dark bool) {
	q.modules[y][x] = dark
	q.isFunc[y][x] = true
}

func abs(a int) int {
	if a < 0 {
		return -a
	}
	return a
}

func (q *qrCode) drawFunctionPatterns(ver int) {
	n := q.size
	for i := 0; i < n; i++ {
		q.setFunc(6, i, i%2 == 0)
		q.setFunc(i, 6, i%2 == 0)
	}
	q.drawFinder(3, 3)
	q.drawFinder(n-4, 3)
	q.drawFinder(3, n-4)
	pos := qrAlignPos[ver]
	for i := range pos {
		for j := range pos {
			if (i == 0 && j == 0) || (i == 0 && j == len(pos)-1) || (i == len(pos)-1 && j == 0) {
				continue
			}
			q.drawAlignment(pos[i], pos[j])
		}
	}
	q.drawFormatBits(0) // reserve the area
	q.drawVersion(ver)
}

func (q *qrCode) drawFinder(cx, cy int) {
	for dy := -4; dy <= 4; dy++ {
		for dx := -4; dx <= 4; dx++ {
			d := max(abs(dx), abs(dy))
			x, y := cx+dx, cy+dy
			if x >= 0 && x < q.size && y >= 0 && y < q.size {
				q.setFunc(x, y, d != 2 && d != 4)
			}
		}
	}
}

func (q *qrCode) drawAlignment(cx, cy int) {
	for dy := -2; dy <= 2; dy++ {
		for dx := -2; dx <= 2; dx++ {
			q.setFunc(cx+dx, cy+dy, max(abs(dx), abs(dy)) != 1)
		}
	}
}

func bit(v uint32, i int) bool { return (v>>uint(i))&1 != 0 }

func (q *qrCode) drawFormatBits(mask int) {
	data := uint32(0<<3 | mask) // level M has format bits 00
	rem := data
	for i := 0; i < 10; i++ {
		rem = (rem << 1) ^ ((rem >> 9) * 0x537)
	}
	bits := (data<<10 | rem) ^ 0x5412
	n := q.size
	for i := 0; i <= 5; i++ {
		q.setFunc(8, i, bit(bits, i))
	}
	q.setFunc(8, 7, bit(bits, 6))
	q.setFunc(8, 8, bit(bits, 7))
	q.setFunc(7, 8, bit(bits, 8))
	for i := 9; i < 15; i++ {
		q.setFunc(14-i, 8, bit(bits, i))
	}
	for i := 0; i < 8; i++ {
		q.setFunc(n-1-i, 8, bit(bits, i))
	}
	for i := 8; i < 15; i++ {
		q.setFunc(8, n-15+i, bit(bits, i))
	}
	q.setFunc(8, n-8, true)
}

func (q *qrCode) drawVersion(ver int) {
	if ver < 7 {
		return
	}
	rem := uint32(ver)
	for i := 0; i < 12; i++ {
		rem = (rem << 1) ^ ((rem >> 11) * 0x1F25)
	}
	bits := uint32(ver)<<12 | rem
	for i := 0; i < 18; i++ {
		c := bit(bits, i)
		a := q.size - 11 + i%3
		b := i / 3
		q.setFunc(a, b, c)
		q.setFunc(b, a, c)
	}
}

func gfMul(x, y byte) byte {
	var z byte
	for i := 7; i >= 0; i-- {
		z = (z << 1) ^ ((z >> 7) * 0x1D) // 0x11D without the top bit, byte wraps
		z ^= ((y >> uint(i)) & 1) * x
	}
	return z
}

func rsDivisor(degree int) []byte {
	res := make([]byte, degree)
	res[degree-1] = 1
	root := byte(1)
	for i := 0; i < degree; i++ {
		for j := 0; j < degree; j++ {
			res[j] = gfMul(res[j], root)
			if j+1 < degree {
				res[j] ^= res[j+1]
			}
		}
		root = gfMul(root, 2)
	}
	return res
}

func rsRemainder(data, divisor []byte) []byte {
	res := make([]byte, len(divisor))
	for _, b := range data {
		factor := b ^ res[0]
		copy(res, res[1:])
		res[len(res)-1] = 0
		for i := range res {
			res[i] ^= gfMul(divisor[i], factor)
		}
	}
	return res
}

func qrInterleave(data []byte, ver int) []byte {
	numBlocks := qrNumBlocks[ver]
	eccLen := qrEccPerBlock[ver]
	raw := qrRawModules(ver) / 8
	numShort := numBlocks - raw%numBlocks
	shortLen := raw / numBlocks
	div := rsDivisor(eccLen)
	blocks := make([][]byte, 0, numBlocks)
	k := 0
	for i := 0; i < numBlocks; i++ {
		dl := shortLen - eccLen
		if i >= numShort {
			dl++
		}
		dat := append([]byte(nil), data[k:k+dl]...)
		k += dl
		ecc := rsRemainder(dat, div)
		if i < numShort {
			dat = append(dat, 0)
		}
		blocks = append(blocks, append(dat, ecc...))
	}
	var out []byte
	for i := 0; i < len(blocks[0]); i++ {
		for j, b := range blocks {
			if i != shortLen-eccLen || j >= numShort {
				out = append(out, b[i])
			}
		}
	}
	return out
}

func (q *qrCode) drawCodewords(data []byte) {
	i := 0
	n := q.size
	for right := n - 1; right >= 1; right -= 2 {
		if right == 6 {
			right = 5
		}
		for vert := 0; vert < n; vert++ {
			for j := 0; j < 2; j++ {
				x := right - j
				upward := (right+1)&2 == 0
				y := vert
				if upward {
					y = n - 1 - vert
				}
				if !q.isFunc[y][x] && i < len(data)*8 {
					q.modules[y][x] = bit(uint32(data[i>>3]), 7-i&7)
					i++
				}
			}
		}
	}
}

func (q *qrCode) applyMask(m int) {
	for y := 0; y < q.size; y++ {
		for x := 0; x < q.size; x++ {
			var inv bool
			switch m {
			case 0:
				inv = (x+y)%2 == 0
			case 1:
				inv = y%2 == 0
			case 2:
				inv = x%3 == 0
			case 3:
				inv = (x+y)%3 == 0
			case 4:
				inv = (x/3+y/2)%2 == 0
			case 5:
				inv = x*y%2+x*y%3 == 0
			case 6:
				inv = (x*y%2+x*y%3)%2 == 0
			case 7:
				inv = ((x+y)%2+x*y%3)%2 == 0
			}
			if inv && !q.isFunc[y][x] {
				q.modules[y][x] = !q.modules[y][x]
			}
		}
	}
}

func (q *qrCode) penalty() int {
	n := q.size
	res := 0
	pat1 := [11]bool{true, false, true, true, true, false, true, false, false, false, false}
	pat2 := [11]bool{false, false, false, false, true, false, true, true, true, false, true}
	for v := 0; v < 2; v++ {
		get := func(a, b int) bool {
			if v == 1 {
				return q.modules[b][a]
			}
			return q.modules[a][b]
		}
		for a := 0; a < n; a++ {
			run := 1
			for b := 1; b < n; b++ {
				if get(a, b) == get(a, b-1) {
					run++
					if run == 5 {
						res += 3
					} else if run > 5 {
						res++
					}
				} else {
					run = 1
				}
			}
			for b := 0; b+11 <= n; b++ {
				m1, m2 := true, true
				for k := 0; k < 11; k++ {
					c := get(a, b+k)
					if c != pat1[k] {
						m1 = false
					}
					if c != pat2[k] {
						m2 = false
					}
				}
				if m1 || m2 {
					res += 40
				}
			}
		}
	}
	dark := 0
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			if q.modules[y][x] {
				dark++
			}
			if x+1 < n && y+1 < n {
				c := q.modules[y][x]
				if c == q.modules[y][x+1] && c == q.modules[y+1][x] && c == q.modules[y+1][x+1] {
					res += 3
				}
			}
		}
	}
	total := n * n
	k := (abs(dark*20-total*10)+total-1)/total - 1
	if k > 0 {
		res += k * 10
	}
	return res
}

// svg renders the code as a crisp, scalable image with a quiet zone.
func (q *qrCode) svg(dark, light string) string {
	const quiet = 4
	dim := q.size + quiet*2
	var sb strings.Builder
	fmt.Fprintf(&sb, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" shape-rendering="crispEdges" role="img" aria-label="QR code"><rect width="%d" height="%d" fill="%s"/><path fill="%s" d="`, dim, dim, dim, dim, light, dark)
	for y := 0; y < q.size; y++ {
		for x := 0; x < q.size; {
			if !q.modules[y][x] {
				x++
				continue
			}
			start := x
			for x < q.size && q.modules[y][x] {
				x++
			}
			fmt.Fprintf(&sb, "M%d %dh%dv1h-%dz", start+quiet, y+quiet, x-start, x-start)
		}
	}
	sb.WriteString(`"/></svg>`)
	return sb.String()
}

// terminal renders the code with half-block characters, two rows per line.
// Light modules are drawn as filled blocks, which gives the right polarity on
// the usual dark terminal background.
func (q *qrCode) terminal() string {
	const quiet = 2
	light := func(x, y int) bool {
		if x < 0 || y < 0 || x >= q.size || y >= q.size {
			return true
		}
		return !q.modules[y][x]
	}
	var sb strings.Builder
	for y := -quiet; y < q.size+quiet; y += 2 {
		for x := -quiet; x < q.size+quiet; x++ {
			top, bot := light(x, y), light(x, y+1)
			switch {
			case top && bot:
				sb.WriteString("█")
			case top:
				sb.WriteString("▀")
			case bot:
				sb.WriteString("▄")
			default:
				sb.WriteString(" ")
			}
		}
		sb.WriteString("\n")
	}
	return sb.String()
}
