package main

import "math"

// Mirror the sky and shoreline before drawing foreground objects.
// The top row is the horizon, so the water never samples itself.
func (p *pixelScene) reflectWater(top int, t float64, deep uint32) {
	for y := top; y < sceneH; y++ {
		d := y - top
		wave := math.Sin(float64(d)*1.71 + t*2.7)
		dx := int(wave * (1 + float64(d)*0.09))
		src := max(0, top-1-d+min(d, int(wave*2)))
		for x := 0; x < 320; x++ {
			ink := p[src][max(0, min(319, x+dx))]
			p[y][x] = tint(ink, deep, 0.30+float64(d)*0.005)
		}
	}
	for i := 0; i < 145; i++ {
		x := (i*139 + i*i*11) % 320
		y := top + (i*47+i*i*3)%(sceneH-top)
		f := math.Sin(t*2.4 + float64(i))
		if f > 0 {
			p.box(x, y, 2+i%9, 1, tint(p[y][x], 0xe9faff, f*0.28))
		}
	}
}

func (p *pixelScene) fir(x, y, h int, ink uint32) {
	p.box(x-1, y-h, 2, h, ink)
	for i := 0; i < h*9/10; i++ {
		half := (i + i%max(2, h/6)) / 5
		p.box(x-half, y-h+i, 2*half+1, 1, ink)
	}
}

// Aurora Lake. Pulses of light travel along two folded curtains.
func (p *pixelScene) aurora(t float64) {
	p.gradient(0, 0, 320, 86, 0x090d30, 0x184875)
	p.gradient(0, 86, 320, 34, 0x184875, 0xe092aa)
	for k := 0; k < 2; k++ {
		base, edge := uint32(0x513da2), uint32(0x76bdff)
		if k == 1 {
			base, edge = 0x116c94, 0x56ffd2
		}
		for x := 0; x < 320; x++ {
			u := float64(x) + 99*float64(k)
			fold := math.Sin(u*0.037 + t*0.57)
			bottom := 40 + 16*k + int(22*math.Sin(u*0.017-t*0.36)+10*fold)
			gain := 0.62 + 0.19*math.Sin(u*0.07-t*0.87) + 0.12*math.Sin(u*0.57+t)
			for y := max(0, bottom-55); y <= bottom+6; y++ {
				d := bottom - y
				alpha := 1 - float64(d)/55
				if d < 0 {
					alpha = 1 + float64(d)/7
				}
				hue := tint(base, edge, alpha*alpha)
				p[y][x] = tint(p[y][x], hue, gain*alpha)
			}
		}
	}
	for i := 0; i < 125; i++ {
		x, y := (i*89+i*i*9)%319, (i*29+i*i*3)%83
		glow := 0.65 + 0.35*math.Sin(t*2+float64(i*9))
		c := tint(p[y][x], 0xfff8ea, glow)
		p.box(x, y, 1, 1, c)
		if i%19 == 3 && glow > 0.78 {
			p.box(x-1, y, 3, 1, c)
			p.box(x, y-1, 1, 3, c)
		}
	}
	// Crescent and a brief meteor.
	for y := -11; y <= 11; y++ {
		for x := -11; x <= 11; x++ {
			if x*x+y*y <= 121 && (x-5)*(x-5)+(y+4)*(y+4) > 102 {
				p[31+y][246+x] = 0xfff4ce
			}
		}
	}
	if phase := math.Mod(t+4.8, 6); phase < 0.8 {
		for j := 0; j < 20; j++ {
			x := 144 - int(phase*100) + j
			y := 8 + (144-x)/2
			if y >= 0 {
				p[y][x] = tint(p[y][x], 0xfff3e7, (1-phase/0.8)*(1-float64(j)/20))
			}
		}
	}

	// Jagged snow caps, then overlapping foothills and a spruce shoreline.
	for x := 0; x < 320; x++ {
		p.box(x, 109, 1, 11, 0x243b62)
		for _, peak := range [][2]int{{34, 65}, {90, 81}, {139, 58}, {182, 89}, {232, 70}, {308, 49}} {
			dx := x - peak[0]
			y := peak[1] + int(math.Abs(float64(dx))*0.78) + (x*37%7)/3
			if y >= 112 {
				continue
			}
			rock, ice := uint32(0x243567), uint32(0x78a9cc)
			if dx < 0 {
				rock, ice = 0x385788, 0xb9e8ee
			}
			p.box(x, y, 1, 115-y, rock)
			p.box(x, y, 1, max(0, peak[1]+13+x*11%8-y), ice)
		}
		y := 104 + int(6*math.Sin(float64(x)*0.044)+3*math.Cos(float64(x)*0.09))
		p.box(x, y, 1, 120-y, 0x122848)
	}
	for x := 0; x < 320; x += 3 {
		p.fir(x, 120, 6+x*13%12, 0x081b34)
	}
	p.box(0, 117, 320, 3, 0x081b34)
	p.reflectWater(120, t, 0x071831)

	// A campsite on the near bank.
	for x := 0; x < 320; x++ {
		y := min(146+x/4, 124+(320-x)/3) + x*19%5
		p.box(x, y, 1, 192-y, 0x081626)
	}
	for _, tree := range [][3]int{{7, 162, 107}, {33, 161, 67}, {51, 165, 41}, {277, 153, 55}, {318, 156, 100}, {299, 144, 74}} {
		p.fir(tree[0], tree[1], tree[2], 0x071425)
	}
	for y := 0; y < 28; y++ {
		w := y * 4 / 5
		p.box(222-w, 139+y, 2*w+1, 1, 0xffb44e)
		p.box(222+w, 139+y, 26, 1, tint(0xfb793f, 0xb13238, float64(y)/28))
		p.box(222+w, 139+y, 2, 1, 0x943038)
		p.box(222-w, 139+y, 1, 1, 0xffec9e)
		if y > 7 {
			p.box(222-(y-7)/2, 139+y, y-7, 1, 0x42263b)
		}
	}
	p.box(196, 167, 80, 2, 0x4a2d37)
	p.box(165, 174, 28, 2, 0x823538)
	for i := 0; i < 4; i++ {
		h := 7 + int(5*math.Sin(t*7+float64(i)*2))
		p.box(171+i*4, 174-h, 4, h, 0xff6435)
		p.box(172+i*4, 175-h/2, 2, h/2, 0xffdf74)
	}
	for i := 0; i < 7; i++ {
		age := math.Mod(t*0.8+float64(i)/7, 1)
		p.box(174+i*2+int(age*5), 164-int(19*age), 1, 1, 0xffb653)
	}
}

// A postcard from Wrocław. A blue tram crosses the Odra in front of
// the cathedral spires. The tram, clouds and river move independently.
func (p *pixelScene) oder(t float64) {
	p.gradient(0, 0, 320, 71, 0x4275a0, 0xf6ae86)
	p.gradient(0, 71, 320, 58, 0xf6ae86, 0xffdf94)
	p.dot(216, 63, 26, 0xffefa4)
	for i := 0; i < 10; i++ {
		x := (i*177+int(t*float64(2+i%4)))%420 - 70
		y := 9 + i*47%66
		w := 20 + i*3
		p.box(x, y, w, 2, 0xffc7a6)
		p.box(x+8, y-2, w/2, 3, 0xffcfaa)
		p.box(x+15, y-4, w/4, 3, 0xffd5b6)
		p.box(x+3, y+2, w+3, 1, 0xffe6bc)
	}
	for i := 0; i < 7; i++ {
		x := 332 - (i*13+int(21*t))%430
		y := 26 + i*23%19 + int(3*math.Sin(t+float64(i)))
		wing := int(math.Round(1.7 * math.Sin(5*t+float64(i))))
		for _, sign := range []int{-1, 1} {
			p.box(x+sign, y, 2, 1, 0x49405b)
			p.box(x+sign*3, y+wing/2, 2, 1, 0x49405b)
			p.box(x+sign*4, y+wing, 2, 1, 0x49405b)
		}
	}
	// The roofs of Ostrów Tumski.
	for i := 0; i < 36; i++ {
		h := 14 + i*7%21 + (i*17)%10
		p.box(i*9, 117-h, 10, h, 0xb36564)
	}
	p.box(50, 67, 93, 48, 0x9b433e)
	for j := 0; j < 20; j++ {
		p.box(62-j, 50+j, 67+j*2, 1, 0x8e3839)
		p.box(69+j, 50+j, 60, 1, 0xd0613e)
	}
	for x := 59; x < 142; x += 10 {
		p.box(x, 73, 4, 13, 0x5d3340)
		p.box(x+5, 68, 2, 20, 0xde7e50)
	}
	for _, x := range []int{84, 106} {
		p.box(x-7, 45, 15, 50, 0x9d4739)
		p.box(x+2, 45, 5, 48, 0xd8784b)
		p.box(x-8, 44, 17, 3, 0x483143)
		p.box(x-7, 58, 15, 2, 0xe59a57)
		p.box(x-4, 49, 2, 7, 0x492f40)
		p.box(x, 49, 2, 7, 0x492f40)
		for y := 0; y < 32; y++ {
			w := y / 5
			p.box(x-w, 12+y, w+1, 1, 0x203949)
			p.box(x+1, 12+y, w, 1, 0x3f7772)
		}
		p.box(x, 5, 1, 9, 0x29354a)
		p.box(x-2, 8, 5, 1, 0x29354a)
		p.dot(x, 12, 1, 0xffcb71)
	}
	for i := 0; i < 16; i++ {
		x, y := i*20, 82+i*13%14
		p.box(x, y, 20, 120-y, []uint32{0xf6b568, 0xbf6260, 0xf7cb87, 0x9c5156}[i%4])
		for j := 0; j < 10; j++ {
			p.box(x+9-j, y-10+j, 2*j+2, 1, 0x862f37)
			p.box(x+10, y-10+j, j+1, 1, 0xde5c39)
		}
		p.box(x+2, y-8, 3, 7, 0x74353b)
		for j := 0; j < 3; j++ {
			p.box(x+3+5*j, y+3, 3, 6, 0x6a3640)
			p.box(x+3+5*j, y+4, 2, 3, 0xffdc81)
		}
	}
	for i := 0; i < 42; i++ {
		x, y := i*8, 106-(17*i)%12
		p.dot(x, y, 7+i%4, 0x41404a)
		p.dot(x-3, y-3, 5+i%4, []uint32{0xbd4e2c, 0xda7333, 0xeb9c36, 0x884237}[i%4])
	}
	p.box(0, 112, 320, 19, 0x624251)
	p.box(0, 129, 320, 5, 0x37334a)
	// A tram with warm windows, pantograph and headlamp.
	p.box(0, 78, 320, 1, 0x6b4952)
	x := (int(26*t)+121)%478 - 106
	for i := 0; i < 7; i++ {
		p.box(x+39+i, 78+i, 2, 1, 0x253448)
		p.box(x+39-i, 78+i, 2, 1, 0x253448)
	}
	for car := 0; car < 2; car++ {
		a := x + car*51
		p.box(a+2, 84, 44, 3, 0x304b60)
		p.box(a, 87, 49, 17, 0x12508d)
		p.box(a, 87, 49, 2, 0x65c6ea)
		p.box(a, 96, 49, 1, 0x8fe6ff)
		for j := 0; j < 7; j++ {
			p.box(a+2+j*6, 90, 5, 5, 0xffdf93)
			p.box(a+2+j*6, 90, 5, 1, 0xffaa56)
			if j%3 == 0 {
				p.box(a+3+j*6, 93, 2, 2, 0x68444a)
			}
		}
		p.box(a+44, 89, 4, 7, 0x1d2b4c)
		p.box(a+46, 99, 3, 2, 0xffffbc)
		p.box(a, 103, 50, 3, 0x1b2743)
	}
	// Suspension cables and stone pylons.
	for x := 0; x < 320; x++ {
		d := (x - 160) * (x - 160)
		y := 99 - d/310
		if x < 40 || x > 280 {
			y = 53 + (d-14400)/235
		}
		if x%10 == 0 {
			p.box(x, y, 1, 106-y, 0x35405a)
		}
		p.box(x, y, 1, 2, 0x203348)
	}
	for _, x := range []int{40, 280} {
		p.box(x-8, 54, 16, 79, 0x624556)
		p.box(x-6, 55, 6, 73, 0xb8795e)
		p.box(x-10, 52, 20, 5, 0x573746)
		p.box(x-9, 50, 18, 3, 0xdf9a6a)
		p.box(x-5, 43, 10, 7, 0x273b4c)
		p.box(x-3, 44, 6, 5, 0xffdc80)
		p.box(x-11, 124, 22, 10, 0x312944)
	}
	p.box(0, 105, 320, 10, 0x1d2e43)
	p.box(0, 105, 320, 2, 0x5f8488)
	for i := 0; i < 320; i += 5 {
		p.box(i, 109, 3, 3, 0x396274)
	}
	p.reflectWater(134, t, 0x155579)
	for j := 0; j < 35; j++ {
		x := 201 + (j*17)%32
		y := 137 + (j*23)%55
		p.box(x, y, 2+j%7, 1, tint(0xb87569, 0xffcf75, 0.6+0.4*math.Sin(3*t+float64(j))))
	}
	// A small river boat drifts under the bridge.
	bx := 340 - (int(12*t)+114)%420
	by := 163 + int(math.Round(1.2*math.Sin(t*3)))
	p.box(bx-27, by+3, 54, 4, 0x22334b)
	p.box(bx-30, by, 60, 3, 0xe76035)
	p.box(bx-24, by-2, 52, 2, 0xffdb94)
	p.box(bx-17, by-10, 34, 8, 0xffe2ad)
	for j := 0; j < 5; j++ {
		p.box(bx-15+j*6, by-9, 4, 5, 0x30516b)
	}
	p.box(bx-20, by-12, 40, 2, 0xab3730)
	p.box(bx+11, by-20, 1, 8, 0x4c3041)
	p.box(bx+12, by-20, 8, 2, 0xfff0d7)
	p.box(bx+12, by-18, 8, 2, 0xde4245)
	for j := 0; j < 7; j++ {
		p.box(bx+19+(j*19+int(14*t))%42, by+5+j%4, 8, 1, 0x8bc3cd)
	}
}
