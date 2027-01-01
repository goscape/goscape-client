package pix32

import "errors"

// This file decodes the title picture to the very pixels that Java has. The JPEG
// standard leaves it to the decoder how it rounds and how it enlarges the colour
// planes, which are stored at half the size. image/jpeg does both otherwise than
// the library that AWT uses (libjpeg 6b, with the settings it has by itself), and
// a quarter of the title's pixels came out up to 5 of 255 off.
//
// It reads the one kind of JPEG that title.dat is, and NewPix322 leaves every
// other to image.Decode.

var errOtherJPEG = errors.New("pix32: not a baseline JPEG with its colours at half the size")

type jpegDecoder struct {
	data []byte
	pos  int

	width, height int
	quant         [4][64]int
	huff          [2][4]huffman // DC and AC
	planes        [3]jpegPlane

	bits, nbits int // of the data that were read and not used yet
}

// jpegPlane is one of Y, Cb and Cr.
type jpegPlane struct {
	blocks        int // in each direction of a block of 16x16
	quant, dc, ac int // its tables
	last          int // the DC value of the block before
	stride        int
	pix           []byte
}

type huffman struct {
	first  [17]int // the first code of each length
	count  [17]int
	offset [17]int // where its values begin
	values []byte
}

var zigzag = [64]int{
	0, 1, 8, 16, 9, 2, 3, 10, 17, 24, 32, 25, 18, 11, 4, 5,
	12, 19, 26, 33, 40, 48, 41, 34, 27, 20, 13, 6, 7, 14, 21, 28,
	35, 42, 49, 56, 57, 50, 43, 36, 29, 22, 15, 23, 30, 37, 44, 51,
	58, 59, 52, 45, 38, 31, 39, 46, 53, 60, 61, 54, 47, 55, 62, 63,
}

// decodeJPEG returns the picture as Java's PixelGrabber does, and an error when
// it is broken or of another kind.
func decodeJPEG(data []byte) (p *Pix32, err error) {
	defer func() {
		if recover() != nil { // the data ended early, or a table is too short
			p, err = nil, errOtherJPEG
		}
	}()
	d := &jpegDecoder{data: data, pos: 2}
	for {
		for d.data[d.pos] != 0xFF {
			d.pos++
		}
		for d.data[d.pos] == 0xFF {
			d.pos++
		}
		marker := d.data[d.pos]
		size := d.word(d.pos + 1)
		segment := d.data[d.pos+3 : d.pos+1+size]
		d.pos += 1 + size
		switch marker {
		case 0xDB:
			d.readQuant(segment)
		case 0xC4:
			d.readHuffman(segment)
		case 0xC0:
			if !d.readFrame(segment) {
				return nil, errOtherJPEG
			}
		case 0xDA:
			if d.width == 0 || !d.readScan(segment) {
				return nil, errOtherJPEG
			}
			return d.picture(), nil
		default:
			// Another frame (progressive, lossless), restart markers, or Adobe's
			// marker, which can say that the colours are others.
			if marker == 0xDD || marker == 0xEE || marker > 0xC0 && marker < 0xD0 && marker != 0xC8 && marker != 0xCC {
				return nil, errOtherJPEG
			}
		}
	}
}

func (d *jpegDecoder) word(at int) int { return int(d.data[at])<<8 | int(d.data[at+1]) }

func (d *jpegDecoder) readQuant(s []byte) {
	for len(s) > 0 {
		table := &d.quant[s[0]&15]
		wide := s[0]>>4 != 0
		s = s[1:]
		for _, at := range zigzag {
			if wide {
				table[at] = int(s[0])<<8 | int(s[1])
				s = s[2:]
			} else {
				table[at] = int(s[0])
				s = s[1:]
			}
		}
	}
}

func (d *jpegDecoder) readHuffman(s []byte) {
	for len(s) > 0 {
		var h huffman
		code, offset := 0, 0
		for length := 1; length <= 16; length++ {
			h.first[length], h.count[length], h.offset[length] = code, int(s[length]), offset
			code = (code + h.count[length]) << 1
			offset += h.count[length]
		}
		h.values = s[17 : 17+offset]
		d.huff[s[0]>>4][s[0]&15] = h
		s = s[17+offset:]
	}
}

// readFrame says whether the picture has 8 bits for each value and its colours at
// half the size in both directions.
func (d *jpegDecoder) readFrame(s []byte) bool {
	if s[0] != 8 || s[5] != 3 {
		return false
	}
	d.height, d.width = int(s[1])<<8|int(s[2]), int(s[3])<<8|int(s[4])
	if d.width*d.height > maxPixels {
		return false
	}
	across, down := (d.width+15)/16, (d.height+15)/16
	for i := range d.planes {
		c, want, blocks := s[6+3*i:], byte(0x11), 1
		if i == 0 {
			want, blocks = 0x22, 2
		}
		if c[0] != byte(i+1) || c[1] != want {
			return false
		}
		stride := across * blocks * 8
		d.planes[i] = jpegPlane{blocks: blocks, quant: int(c[2]), stride: stride, pix: make([]byte, stride*down*blocks*8)}
	}
	return d.width > 0 && d.height > 0
}

func (d *jpegDecoder) readScan(s []byte) bool {
	if s[0] != 3 {
		return false
	}
	for i := range d.planes {
		if s[1+2*i] != byte(i+1) {
			return false
		}
		d.planes[i].dc, d.planes[i].ac = int(s[2+2*i]>>4), int(s[2+2*i]&15)
	}
	across, down := (d.width+15)/16, (d.height+15)/16
	for n := range across * down {
		for i := range d.planes {
			p := &d.planes[i]
			for b := range p.blocks * p.blocks {
				x, y := n%across*p.blocks+b%p.blocks, n/across*p.blocks+b/p.blocks
				d.readBlock(p, p.pix[y*8*p.stride+x*8:])
			}
		}
	}
	return true
}

// readBlock reads 8x8 values of a plane to where out begins.
func (d *jpegDecoder) readBlock(p *jpegPlane, out []byte) {
	var block [64]int
	quant := &d.quant[p.quant]
	p.last += d.value(d.symbol(&d.huff[0][p.dc]))
	block[0] = p.last * quant[0]
	for k := 1; k < 64; k++ {
		s := d.symbol(&d.huff[1][p.ac])
		if s&15 == 0 {
			if s != 0xF0 {
				break
			}
			k += 15
			continue
		}
		k += s >> 4
		at := zigzag[k]
		block[at] = d.value(s&15) * quant[at]
	}
	inverseDCT(&block)
	for y := range 8 {
		for x := range 8 {
			out[y*p.stride+x] = clampByte(block[y*8+x] + 128)
		}
	}
}

func (d *jpegDecoder) bit() int {
	if d.nbits == 0 {
		d.bits, d.nbits = int(d.data[d.pos]), 8
		d.pos++
		if d.bits == 0xFF { // a 0 follows, or a marker, where the data end
			if d.data[d.pos] != 0 {
				panic(errOtherJPEG)
			}
			d.pos++
		}
	}
	d.nbits--
	return d.bits >> d.nbits & 1
}

func (d *jpegDecoder) symbol(h *huffman) int {
	code := 0
	for length := 1; length <= 16; length++ {
		code |= d.bit()
		if i := code - h.first[length]; i < h.count[length] {
			return int(h.values[h.offset[length]+i])
		}
		code <<= 1
	}
	panic(errOtherJPEG)
}

// value reads a number of so many bits; the lower half of them are the negative
// ones.
func (d *jpegDecoder) value(size int) int {
	v := 0
	for range size {
		v = v<<1 | d.bit()
	}
	if size > 0 && v < 1<<(size-1) {
		v -= 1<<size - 1
	}
	return v
}

// inverseDCT is jpeg_idct_islow (jidctint.c): the columns first, with two more
// bits than the result has, and then the rows.
func inverseDCT(b *[64]int) {
	for i := range 8 {
		inverseDCT8(b[i:], 8, 13-2)
	}
	for i := range 8 {
		inverseDCT8(b[i*8:], 1, 13+2+3)
	}
}

// inverseDCT8 transforms eight values, step apart, in numbers with 13 bits behind
// the point, and drops the last shift bits.
func inverseDCT8(b []int, step, shift int) {
	z1 := (b[2*step] + b[6*step]) * 4433 // 0.541196100
	even2 := z1 - b[6*step]*15137        // 1.847759065
	even3 := z1 + b[2*step]*6270         // 0.765366865
	even0 := (b[0] + b[4*step]) << 13
	even1 := (b[0] - b[4*step]) << 13
	sum0, sum3, sum1, sum2 := even0+even3, even0-even3, even1+even2, even1-even2

	odd0, odd1, odd2, odd3 := b[7*step], b[5*step], b[3*step], b[step]
	z5 := (odd0 + odd2 + odd1 + odd3) * 9633 // 1.175875602
	z1 = (odd0 + odd3) * -7373               // 0.899976223
	z2 := (odd1 + odd2) * -20995             // 2.562915447
	z3 := (odd0+odd2)*-16069 + z5            // 1.961570560
	z4 := (odd1+odd3)*-3196 + z5             // 0.390180644
	odd0 = odd0*2446 + z1 + z3               // 0.298631336
	odd1 = odd1*16819 + z2 + z4              // 2.053119869
	odd2 = odd2*25172 + z2 + z3              // 3.072711026
	odd3 = odd3*12299 + z1 + z4              // 1.501321110

	half := 1 << (shift - 1)
	b[0], b[7*step] = (sum0+odd3+half)>>shift, (sum0-odd3+half)>>shift
	b[step], b[6*step] = (sum1+odd2+half)>>shift, (sum1-odd2+half)>>shift
	b[2*step], b[5*step] = (sum2+odd1+half)>>shift, (sum2-odd1+half)>>shift
	b[3*step], b[4*step] = (sum3+odd0+half)>>shift, (sum3-odd0+half)>>shift
}

// colour is the value of a colour plane for a pixel: three parts of the value
// that covers it and one of the next one over, in both directions (h2v2_fancy_upsample,
// jdsample.c).
func (d *jpegDecoder) colour(p *jpegPlane, x, y int) int {
	clamp := func(v, size int) int { return max(0, min((size+1)/2-1, v)) }
	near, far := y/2, clamp(y/2-1+y%2*2, d.height)
	sum := func(x int) int { return 3*int(p.pix[near*p.stride+x]) + int(p.pix[far*p.stride+x]) }
	return (3*sum(x/2) + sum(clamp(x/2-1+x%2*2, d.width)) + 8 - x%2) >> 4
}

// picture puts the planes together (ycc_rgb_convert, jdcolor.c).
func (d *jpegDecoder) picture() *Pix32 {
	p := NewPix321(d.width, d.height)
	for y := range d.height {
		for x := range d.width {
			light := int(d.planes[0].pix[y*d.planes[0].stride+x])
			cb, cr := d.colour(&d.planes[1], x, y)-128, d.colour(&d.planes[2], x, y)-128
			r := clampByte(light + (91881*cr+1<<15)>>16)           // 1.40200
			g := clampByte(light + (-22554*cb-46802*cr+1<<15)>>16) // 0.34414, 0.71414
			b := clampByte(light + (116130*cb+1<<15)>>16)          // 1.77200
			p.Pixels[y*d.width+x] = 0xFF<<24 | int(r)<<16 | int(g)<<8 | int(b)
		}
	}
	return p
}

func clampByte(v int) byte { return byte(max(0, min(255, v))) }
