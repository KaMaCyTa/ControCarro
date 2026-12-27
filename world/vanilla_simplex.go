//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package world

import "math"

type simplexNoise115 struct {
	xo, yo, zo float32
	p          [512]int
}

var simplexGrad115 = [12][3]int{
	{1, 1, 0}, {-1, 1, 0}, {1, -1, 0}, {-1, -1, 0},
	{1, 0, 1}, {-1, 0, 1}, {1, 0, -1}, {-1, 0, -1},
	{0, 1, 1}, {0, -1, 1}, {0, 1, -1}, {0, -1, -1},
}

func newSimplexNoise115(r *mtRandom) *simplexNoise115 {
	n := &simplexNoise115{
		xo: float32(r.Float64()) * 256,
		yo: float32(r.Float64()) * 256,
		zo: float32(r.Float64()) * 256,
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

func simplexDot2F32115(g [3]int, x, y float32) float32 {
	return float32(g[0])*x + float32(g[1])*y
}

func floorIntF32115(v float32) int {
	i := int(v)
	if v < float32(i) {
		return i - 1
	}
	return i
}

func (n *simplexNoise115) value2DF32(x, z float32) float32 {
	const (
		f2 = float32(0.36602540378443864676372317075294)
		g2 = float32(0.21132486540518711774542560974902)
	)
	px := x + n.xo
	pz := z + n.yo
	s := (px + pz) * f2
	i := floorIntF32115(px + s)
	j := floorIntF32115(pz + s)
	t := float32(i+j) * g2
	x0 := px - (float32(i) - t)
	y0 := pz - (float32(j) - t)

	i1, j1 := 0, 1
	if x0 > y0 {
		i1, j1 = 1, 0
	}
	x1 := x0 - float32(i1) + g2
	y1 := y0 - float32(j1) + g2
	x2 := x0 - 1 + 2*g2
	y2 := y0 - 1 + 2*g2

	ii, jj := i&255, j&255
	gi0 := n.p[ii+n.p[jj]] % 12
	gi1 := n.p[ii+i1+n.p[jj+j1]] % 12
	gi2 := n.p[ii+1+n.p[jj+1]] % 12

	var n0, n1, n2 float32
	q0 := float32(0.5) - x0*x0 - y0*y0
	if q0 > 0 {
		q0 *= q0
		n0 = q0 * q0 * simplexDot2F32115(simplexGrad115[gi0], x0, y0)
	}
	q1 := float32(0.5) - x1*x1 - y1*y1
	if q1 > 0 {
		q1 *= q1
		n1 = q1 * q1 * simplexDot2F32115(simplexGrad115[gi1], x1, y1)
	}
	q2 := float32(0.5) - x2*x2 - y2*y2
	if q2 > 0 {
		q2 *= q2
		n2 = q2 * q2 * simplexDot2F32115(simplexGrad115[gi2], x2, y2)
	}
	return float32(70) * (n0 + n1 + n2)
}

func (n *simplexNoise115) value2D(x, z float64) float64 {
	return float64(n.value2DF32(float32(x), float32(z)))
}

func (n *simplexNoise115) add2D(out []float64, x, z float64, xs, zs int, xScale, zScale, amplitude float64) {

	idx := 0
	fx, fz := float32(x), float32(z)
	fxScale, fzScale, famp := float32(xScale), float32(zScale), float32(amplitude)
	for dz := 0; dz < zs; dz++ {
		pz := (fz + float32(dz)) * fzScale
		for dx := 0; dx < xs; dx++ {
			px := (fx + float32(dx)) * fxScale
			old := float32(out[idx])
			out[idx] = float64(old + n.value2DF32(px, pz)*famp)
			idx++
		}
	}
}

type perlinSimplexNoise115 struct {
	levels []*simplexNoise115
}

func newPerlinSimplexNoise115(r *mtRandom, levels int) *perlinSimplexNoise115 {
	p := &perlinSimplexNoise115{levels: make([]*simplexNoise115, levels)}
	for i := range p.levels {
		p.levels[i] = newSimplexNoise115(r)
	}
	return p
}

func (p *perlinSimplexNoise115) value2D(x, z float64) float64 {
	freq := float32(1)
	total := float32(0)
	fx, fz := float32(x), float32(z)
	for _, n := range p.levels {
		total += n.value2DF32(fx*freq, fz*freq) / freq
		freq *= float32(0.5)
	}
	return float64(total)
}

func (p *perlinSimplexNoise115) region2D(x, z float64, xs, zs int, xScale, zScale, sizeScale, powScale float64) []float64 {
	out := make([]float64, xs*zs)
	xScale /= 1.5
	zScale /= 1.5
	freq := 1.0
	pow := 1.0
	for _, n := range p.levels {
		n.add2D(out, x, z, xs, zs, xScale*freq, zScale*freq, 0.55/pow)
		freq *= sizeScale
		pow *= powScale
	}
	return out
}

func almostEqual115(a, b, eps float64) bool { return math.Abs(a-b) <= eps }
