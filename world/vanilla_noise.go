//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package world

import "math"

type improvedNoise115 struct {
	xo, yo, zo float64
	p          [512]int
}

func newImprovedNoise115(r *mtRandom) *improvedNoise115 {
	n := &improvedNoise115{
		xo: r.Float64() * 256,
		yo: r.Float64() * 256,
		zo: r.Float64() * 256,
	}
	for i := 0; i < 256; i++ {
		n.p[i] = i
	}
	for i := 0; i < 256; i++ {
		j := i + r.Intn(256-i)
		n.p[i], n.p[j] = n.p[j], n.p[i]
		n.p[i+256] = n.p[i]
	}
	return n
}

func fade115(t float64) float64       { return t * t * t * (t*(t*6-15) + 10) }
func lerp115(t, a, b float64) float64 { return a + t*(b-a) }

func grad115(hash int, x, y, z float64) float64 {
	h := hash & 15
	u := y
	if h < 8 {
		u = x
	}
	v := z
	if h < 4 {
		v = y
	} else if h == 12 || h == 14 {
		v = x
	}
	if h&1 != 0 {
		u = -u
	}
	if h&2 != 0 {
		v = -v
	}
	return u + v
}

func grad2_115(hash int, x, z float64) float64 {
	h := hash & 15
	u := 0.0
	if h&8 == 0 {
		u = x
	}
	v := z
	if h < 4 {
		v = 0
	} else if h == 12 || h == 14 {
		v = x
	}
	if h&1 != 0 {
		u = -u
	}
	if h&2 != 0 {
		v = -v
	}
	return u + v
}

func floorInt115(v float64) int {
	i := int(v)
	if v < float64(i) {
		return i - 1
	}
	return i
}

func (n *improvedNoise115) value(x, y, z float64) float64 {
	x += n.xo
	y += n.yo
	z += n.zo
	xf, yf, zf := floorInt115(x), floorInt115(y), floorInt115(z)
	X, Y, Z := xf&255, yf&255, zf&255
	x -= float64(xf)
	y -= float64(yf)
	z -= float64(zf)
	u, v, w := fade115(x), fade115(y), fade115(z)
	A := n.p[X] + Y
	AA := n.p[A] + Z
	AB := n.p[A+1] + Z
	B := n.p[X+1] + Y
	BA := n.p[B] + Z
	BB := n.p[B+1] + Z
	return lerp115(w,
		lerp115(v,
			lerp115(u, grad115(n.p[AA], x, y, z), grad115(n.p[BA], x-1, y, z)),
			lerp115(u, grad115(n.p[AB], x, y-1, z), grad115(n.p[BB], x-1, y-1, z))),
		lerp115(v,
			lerp115(u, grad115(n.p[AA+1], x, y, z-1), grad115(n.p[BA+1], x-1, y, z-1)),
			lerp115(u, grad115(n.p[AB+1], x, y-1, z-1), grad115(n.p[BB+1], x-1, y-1, z-1))))
}

func (n *improvedNoise115) add(buf []float64, ox, oy, oz float64, xs, ys, zs int, xScale, yScale, zScale, amp float64) {
	invAmp := 1.0 / amp
	p := 0
	for x := 0; x < xs; x++ {
		px := ox + float64(x)*xScale + n.xo
		xf := floorInt115(px)
		X := xf & 255
		fx := px - float64(xf)
		u := fade115(fx)
		for z := 0; z < zs; z++ {
			pz := oz + float64(z)*zScale + n.zo
			zf := floorInt115(pz)
			Z := zf & 255
			fz := pz - float64(zf)
			w := fade115(fz)
			if ys == 1 {
				A := n.p[X]
				AA := n.p[A] + Z
				B := n.p[X+1]
				BA := n.p[B] + Z
				v0 := lerp115(u, grad2_115(n.p[AA], fx, fz), grad115(n.p[BA], fx-1, 0, fz))
				v2 := lerp115(u, grad115(n.p[AA+1], fx, 0, fz-1), grad115(n.p[BA+1], fx-1, 0, fz-1))
				buf[p] += lerp115(w, v0, v2) * invAmp
				p++
				continue
			}
			for y := 0; y < ys; y++ {
				py := oy + float64(y)*yScale + n.yo
				yf := floorInt115(py)
				Y := yf & 255
				fy := py - float64(yf)
				v := fade115(fy)
				A := n.p[X] + Y
				AA := n.p[A] + Z
				AB := n.p[A+1] + Z
				B := n.p[X+1] + Y
				BA := n.p[B] + Z
				BB := n.p[B+1] + Z
				v0 := lerp115(u, grad115(n.p[AA], fx, fy, fz), grad115(n.p[BA], fx-1, fy, fz))
				v1 := lerp115(u, grad115(n.p[AB], fx, fy-1, fz), grad115(n.p[BB], fx-1, fy-1, fz))
				v2 := lerp115(u, grad115(n.p[AA+1], fx, fy, fz-1), grad115(n.p[BA+1], fx-1, fy, fz-1))
				v3 := lerp115(u, grad115(n.p[AB+1], fx, fy-1, fz-1), grad115(n.p[BB+1], fx-1, fy-1, fz-1))
				buf[p] += lerp115(w, lerp115(v, v0, v1), lerp115(v, v2, v3)) * invAmp
				p++
			}
		}
	}
}

type perlinNoise115 struct{ levels []*improvedNoise115 }

func newPerlinNoise115(r *mtRandom, levels int) *perlinNoise115 {
	p := &perlinNoise115{levels: make([]*improvedNoise115, levels)}
	for i := range p.levels {
		p.levels[i] = newImprovedNoise115(r)
	}
	return p
}

func (p *perlinNoise115) region3D(x, y, z, xs, ys, zs int, xScale, yScale, zScale float64) []float64 {
	out := make([]float64, xs*ys*zs)
	pow := 1.0
	for _, n := range p.levels {
		xx := float64(x) * pow * xScale
		yy := float64(y) * pow * yScale
		zz := float64(z) * pow * zScale
		xb := math.Floor(xx)
		zb := math.Floor(zz)
		xx -= xb
		zz -= zb

		xb = math.Mod(xb, 16777216)
		zb = math.Mod(zb, 16777216)
		xx += xb
		zz += zb
		n.add(out, xx, yy, zz, xs, ys, zs, xScale*pow, yScale*pow, zScale*pow, pow)
		pow *= 0.5
	}
	return out
}

func (p *perlinNoise115) region2D(x, z, xs, zs int, xScale, zScale float64) []float64 {
	return p.region3D(x, 10, z, xs, 1, zs, xScale, 1, zScale)
}
