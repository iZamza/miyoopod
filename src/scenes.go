package main

import (
	"image"
	"math"
)

// Author the scenes at 320x192. Integer scaling keeps edges crisp and
// leaves the lower 96 native pixels for the Now Playing strip.
type pixelScene [sceneH][320]uint32

func (p *pixelScene) expand(dst *image.RGBA) {
	for y := range p {
		i := 2 * y * dst.Stride
		row := dst.Pix[i : i+320*8]
		for x, rgb := range p[y] {
			j := 8 * x
			row[j], row[j+1], row[j+2], row[j+3] = byte(rgb>>16), byte(rgb>>8), byte(rgb), 255
			copy(row[j+4:j+8], row[j:j+4])
		}
		copy(dst.Pix[i+dst.Stride:], row)
	}
}

func (p *pixelScene) box(x, y, w, h int, ink uint32) {
	left, right := max(x, 0), min(x+w, 320)
	for j := max(y, 0); j < min(y+h, sceneH); j++ {
		for i := left; i < right; i++ {
			p[j][i] = ink
		}
	}
}

func (p *pixelScene) dot(x, y, r int, ink uint32) {
	for j := -r; j <= r; j++ {
		dx := int(math.Sqrt(float64(r*r - j*j)))
		p.box(x-dx, y+j, dx*2+1, 1, ink)
	}
}

func tint(a, b uint32, weight float64) uint32 {
	w := uint32(256 * max(0.0, min(1.0, weight)))
	const mask = 0xff00ff
	rb := ((a&mask)*(256-w) + (b&mask)*w) >> 8
	g := ((a&0xff00)*(256-w) + (b&0xff00)*w) >> 8
	return rb&mask | g&0xff00
}

func (p *pixelScene) gradient(x, y, w, h int, a, b uint32) {
	for j := 0; j < h; j++ {
		p.box(x, y+j, w, 1, tint(a, b, float64(j)/float64(h)))
	}
}

// A low sun with cutout bands, receding lights and lane markers moving
// in perspective. Everything is time-based, including the car's suspension.
func (p *pixelScene) drive(t float64) {
	p.gradient(0, 0, 320, 66, 0x100e34, 0x993c99)
	p.gradient(0, 66, 320, 40, 0x993c99, 0xff8566)
	for i := 1; i < 80; i++ {
		x, y := (i*117+i*i*7)%320, (i*53)%65
		c := tint(0x714b94, 0xffedd7, 0.55+0.45*math.Sin(t*2+float64(i)))
		p.box(x, y, 1, 1, c)
		if i%13 == 0 {
			p.box(x-1, y, 3, 1, c)
			p.box(x, y-1, 1, 3, c)
		}
	}
	for y := -38; y <= 38; y++ {
		if y > -6 && (y+6)%7 <= (y+4)/13 {
			continue
		}
		r := int(math.Sqrt(float64(38*38 - y*y)))
		p.box(160-r, 65+y, 2*r+1, 1, tint(0xffea89, 0xff237b, float64(y+38)/76))
	}
	for i := 0; i < 11; i++ {
		x := (i*137+int(t*4))%420 - 76
		y := 41 + i*23%42
		p.box(x, y, 24+i*3, 1, 0xf46d99)
		p.box(x+8, y+2, 19, 1, 0xff9983)
	}
	for layer := 0; layer < 2; layer++ {
		for x := 0; x < 320; x++ {
			u := float64(x) + t*float64(2+layer*3)
			height := math.Abs(float64(x-160)) * (0.18 + 0.09*math.Sin(u*0.08) + 0.06*math.Sin(u*0.17))
			y := 94 + layer*7 - int(height)
			p.box(x, y, 1, 106-y, []uint32{0x683887, 0x34235e}[layer])
			p.box(x, y, 1, 1, 0xb7549e)
		}
	}
	for i := 0; i < 48; i++ {
		x := i*7 - 5
		h := 5 + (i*17+i*i*3)%24
		if x > 120 && x < 197 {
			h /= 2
		}
		p.box(x, 106-h, 8, h, 0x201944)
		if h > 19 {
			p.box(x+3, 99-h, 1, 8, 0x271644)
			p.box(x+3, 99-h, 1, 1, 0xff778a)
		}
		for k := 2; k < h; k += 4 {
			if (k+i)%3 != 0 {
				p.box(x+2, 106-k, 2, 1, []uint32{0x5ba9e0, 0xe75d99, 0xffce81}[i%3])
			}
		}
	}
	p.gradient(0, 106, 320, 86, 0x572862, 0x0d1029)
	for j := 0; j < 86; j++ {
		y, w := j+106, 9+j*2
		p.box(160-w, y, w*2, 1, tint(0x632851, 0x131332, float64(j)/48))
		for _, sign := range []int{-1, 1} {
			p.box(159+sign*w, y, 3, 1, 0xff5494)
			p.box(160+sign*(w+6), y, 1, 1, 0x59d3ff)
		}
	}
	for i := 0; i < 12; i++ {
		z := math.Mod(float64(i)+t*2.7, 12) / 12
		d := z * z
		y, length := 106+int(86*d), 1+int(7*z)
		for _, sign := range []int{-1, 1} {
			for k := 0; k < length; k++ {
				p.box(160+sign*(4+(y+k-106)*4/5), y+k, 1+int(d*4), 1, 0xffbfcb)
			}
			x, h := 160+sign*(12+int(205*d)), 3+int(115*d)
			p.box(x, y-h, 1+int(z*2), h, 0x110e2a)
			p.box(x+min(0, -sign*h/4), y-h, h/4+1, 2, 0x231538)
			p.box(x-sign*h/5, y-h+1, 1+int(10*d), 2, 0xffcf88)
		}
	}
	x, y := 160+int(8*math.Sin(t*0.69)), 155+int(math.Round(0.65*math.Sin(7*t)))
	p.box(x-43, y+11, 86, 4, 0x271033)
	p.box(x-32, y+14, 64, 2, 0x922466)
	for _, dx := range []int{-34, 23} {
		p.box(x+dx, y+1, 11, 12, 0x08091e)
	}
	for i := 0; i < 14; i++ {
		w := 20 + i
		p.box(x-w, y-20+i, w*2, 1, 0xec597f)
		if i > 1 {
			p.box(x-w+4, y-20+i, w*2-8, 1, tint(0x934072, 0x191938, float64(i)/10))
		}
	}
	p.box(x-37, y-7, 74, 16, 0x100e27)
	p.box(x-39, y-6, 78, 10, 0x441639)
	p.box(x-36, y-10, 72, 3, 0x17122b)
	p.box(x-36, y-10, 72, 1, 0xff7992)
	p.box(x-38, y+5, 76, 2, 0xce366d)
	for _, dx := range []int{-36, 12} {
		p.box(x+dx, y-4, 24, 6, 0xff2855)
		for j := 0; j < 3; j++ {
			p.box(x+dx+2+j*8, y-3, 5, 3, 0xffceb0)
		}
	}
	p.box(x-7, y, 14, 5, 0xf8c19a)
	p.box(x-5, y+2, 10, 1, 0x5b354c)
}

// Warm lamplight, snow beyond the window, breathing cat and a log fire.
func (p *pixelScene) cabin(t float64) {
	const wood = 0x412132
	const edge = 0x20182a
	flicker := 0.5 + 0.28*math.Sin(7*t) + 0.19*math.Sin(11*t)
	p.gradient(0, 0, 320, 150, 0x2a192b, 0x844032)
	for x := 0; x < 320; x += 16 {
		p.box(x, 0, 2, 148, wood)
		p.box(x+3, 0, 1, 142, 0x784034)
	}
	p.box(0, 145, 320, 47, 0x502332)
	for y := 146; y < 192; y += 9 {
		p.box(0, y, 320, 1, 0x2e1927)
		p.box(y%26, y+1, 244, 1, tint(0x9b4838, 0xe18048, flicker))
	}
	// Window and distant snowy pines.
	p.box(19, 13, 118, 102, edge)
	p.gradient(25, 19, 106, 90, 0x132344, 0x6786ab)
	p.dot(100, 40, 12, 0xffe6ad)
	p.dot(95, 36, 11, 0x233961)
	for i := 0; i < 7; i++ {
		x, h := 38+i*13, 23+i*23%35
		for j := 0; j < h; j++ {
			w := j/6 + (j%10)/3
			p.box(x-w, 106-h+j, 2*w+1, 1, 0x263855)
		}
	}
	for i := 0; i < 95; i++ {
		x := 27 + (i*37+int(5+5*math.Sin(t+float64(i))))%101
		y := 20 + (i*29+int(t*float64(8+5*(i%4))))%83
		p.box(x, y, 1+i%2, 1+i%2, 0xb9e8ff)
	}
	p.box(25, 103, 106, 6, 0xafcde4)
	p.box(75, 18, 5, 92, wood)
	p.box(23, 61, 110, 4, wood)
	p.box(14, 111, 130, 7, edge)
	p.box(14, 111, 130, 2, 0xe8945c)
	// Brickwork and mantel.
	for j := 0; j < 17; j++ {
		p.box(174, j*9, 127, 9, 0x40202c)
		for x := 174 - (j%2)*18; x < 300; x += 36 {
			p.box(max(174, x), j*9, min(x+34, 301)-max(174, x), 7,
				[]uint32{0x874238, 0x783338, 0x63303a}[(j+x/6)%3])
		}
	}
	p.box(163, 55, 149, 10, edge)
	p.box(163, 54, 149, 4, 0xe79055)
	for i := 0; i < 5; i++ {
		h := 12 + i*11%18
		p.box(177+i*6, 54-h, 5, h, []uint32{0x41918b, 0xe49352, 0xb04741}[i%3])
		p.box(177+i*6, 58-h, 5, 1, 0xffca74)
	}
	p.dot(237, 34, 19, edge)
	p.dot(237, 34, 15, 0xffcf88)
	p.box(236, 23, 2, 12, wood)
	p.box(237, 33, 8, 2, wood)
	for i := 0; i < 3; i++ {
		x, y := 272+9*i, 40+i*7%10
		p.box(x, y, 6, 54-y, 0xffc48a)
		p.dot(x+2, y-4, 2, 0xffed94)
		p.box(x+2+int(math.Round(math.Sin(6*t+float64(i)))), y-8, 1, 4, 0xffb345)
	}
	p.box(186, 72, 103, 76, 0x341828)
	p.gradient(192, 78, 91, 67, 0x170f20, tint(0xce3e23, 0xff822d, flicker))
	for i := 0; i < 18; i++ {
		z := math.Mod(t*0.56+float64(i)*0.27, 1)
		p.box(202+i*23%73+int(3*math.Sin(t*4+float64(i))), 137-int(z*56), 1, 2, 0xffad48)
	}
	for k := 0; k < 3; k++ {
		for i := 0; i < 8; i++ {
			x := 203+i*10
			h := 28 + int(10*math.Sin(5*t+float64(i)*3)+7*math.Sin(9*t+float64(i))) - k*8
			for j := 0; j < h; j++ {
				w := (8-k*2)*(h-j)/h
				lean := int(4 * math.Sin(5*t+float64(j)*0.15+float64(i)) * float64(j) / float64(h))
				p.box(x-w+lean, 140-j, 2*w+1, 1, []uint32{0xff5322, 0xff9f28, 0xffec83}[k])
			}
		}
	}
	for i := 0; i < 3; i++ {
		x := 198+i*27
		p.box(x, 136, 27, 8, 0x632335)
		p.box(x+1, 136, 23, 2, 0xff9140)
		p.dot(x+3, 140, 4, 0x9c4330)
	}
	p.box(160, 145, 152, 8, 0x381d2a)
	p.box(160, 145, 152, 2, 0xe07840)
	// Mug on the sill.
	p.dot(59, 102, 6, 0xc36644)
	p.dot(59, 102, 4, 0x263855)
	p.box(40, 95, 17, 16, 0xed8956)
	p.box(40, 95, 17, 2, 0xffdc90)
	for i := 0; i < 16; i++ {
		p.box(48+int(2*math.Sin(3*t+float64(i)*0.48)), 91-i, 2, 1, 0xb8a6ac)
	}
	// Woven cushion and ginger cat.
	p.box(16, 164, 151, 16, 0x261726)
	p.box(22, 157, 138, 18, 0x963c49)
	p.box(32, 153, 117, 6, 0xd8564c)
	p.box(25, 167, 130, 2, 0xffb264)
	for x := 29; x < 156; x += 9 {
		p.box(x, 165, 3, 6, 0xffab5d)
	}
	breathe := int(math.Round(math.Sin(t * 2)))
	p.dot(95, 144+breathe, 20, 0xcc602d)
	p.dot(116, 144+breathe, 19, 0xed8a3c)
	p.box(81, 140, 54, 20, 0xee8a3c)
	for i := 0; i < 3; i++ {
		p.box(96+9*i, 126+breathe, 4, 10-i, 0xb84d30)
	}
	for j := 0; j < 13; j++ {
		p.box(50, 124+j, j+1, 1, 0xe87f35)
		p.box(85-j, 124+j, j+1, 1, 0xe87f35)
	}
	p.dot(68, 144, 18, 0xffa648)
	p.box(49, 140, 38, 13, 0xffa648)
	p.box(57, 145, 7, 2, wood)
	p.box(73, 145, 7, 2, wood)
	p.dot(65, 151, 5, 0xffda90)
	p.dot(72, 151, 5, 0xffda90)
	p.box(67, 148, 4, 3, wood)
	p.box(82, 153, 49, 9, 0xb44a2b)
	p.dot(83, 157, 5, 0xffd791)
}
