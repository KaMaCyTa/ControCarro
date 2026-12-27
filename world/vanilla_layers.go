//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package world

const (
	layerMul uint64 = 6364136223846793005
	layerAdd uint64 = 1442695040888963407
)

type layer115 interface{ area(x, z, w, h int) []int }

type layerRNG115 struct {
	base, world, chunk uint64
}

func mixLayer115(v, add uint64) uint64 { return v*(v*layerMul+layerAdd) + add }

func newLayerRNG115(base int64, worldSeed uint64) layerRNG115 {
	b := uint64(base)
	b = mixLayer115(b, uint64(base))
	b = mixLayer115(b, uint64(base))
	b = mixLayer115(b, uint64(base))
	w := worldSeed
	w = mixLayer115(w, b)
	w = mixLayer115(w, b)
	w = mixLayer115(w, b)
	return layerRNG115{base: b, world: w}
}

func (r *layerRNG115) init(x, z int) {
	c := r.world
	c = mixLayer115(c, uint64(int64(x)))
	c = mixLayer115(c, uint64(int64(z)))
	c = mixLayer115(c, uint64(int64(x)))
	c = mixLayer115(c, uint64(int64(z)))
	r.chunk = c
}

func (r *layerRNG115) next(n int) int {
	if n <= 0 {
		return 0
	}
	v := int64(r.chunk) >> 24
	res := int(v % int64(n))
	if res < 0 {
		res += n
	}
	r.chunk = mixLayer115(r.chunk, r.world)
	return res
}

func choose2(r *layerRNG115, a, b int) int {
	if r.next(2) == 0 {
		return a
	}
	return b
}
func choose4(r *layerRNG115, a, b, c, d int) int { return []int{a, b, c, d}[r.next(4)] }
func modeOrRandom115(r *layerRNG115, a, b, c, d int) int {
	if b == c && c == d {
		return b
	}
	if a == b && a == c {
		return a
	}
	if a == b && a == d {
		return a
	}
	if a == c && a == d {
		return a
	}
	if a == b && c != d {
		return a
	}
	if a == c && b != d {
		return a
	}
	if a == d && b != c {
		return a
	}
	if b == c && a != d {
		return b
	}
	if b == d && a != c {
		return b
	}
	if c == d && a != b {
		return c
	}
	return choose4(r, a, b, c, d)
}

func floorDiv2(v int) int { return v >> 1 }

type funcLayer115 struct {
	f func(int, int, int, int) []int
}

func (l funcLayer115) area(x, z, w, h int) []int { return l.f(x, z, w, h) }

func islandLayer115(seed uint64) layer115 {
	rng := newLayerRNG115(1, seed)
	return funcLayer115{func(x, z, w, h int) []int {
		out := make([]int, w*h)
		for dz := 0; dz < h; dz++ {
			for dx := 0; dx < w; dx++ {
				r := rng
				r.init(x+dx, z+dz)
				if r.next(10) == 0 {
					out[dx+dz*w] = 1
				}
			}
		}
		if x <= 0 && x+w > 0 && z <= 0 && z+h > 0 {
			out[-x+(-z)*w] = 1
		}
		return out
	}}
}

func zoomLayer115(seed uint64, base int64, parent layer115, fuzzy bool) layer115 {
	return zoomLayerWithRNG115(newLayerRNG115(base, seed), parent, fuzzy)
}

func zoomLayerUninitialized115(base int64, parent layer115, fuzzy bool) layer115 {
	rng := newLayerRNG115(base, 0)
	rng.world = 0
	return zoomLayerWithRNG115(rng, parent, fuzzy)
}

func zoomLayerWithRNG115(rng0 layerRNG115, parent layer115, fuzzy bool) layer115 {
	return funcLayer115{func(x, z, w, h int) []int {
		px, pz := floorDiv2(x), floorDiv2(z)
		pw, ph := (w>>1)+2, (h>>1)+2
		p := parent.area(px, pz, pw, ph)
		tw, th := (pw-1)*2, (ph-1)*2
		t := make([]int, tw*th)
		for zz := 0; zz < ph-1; zz++ {
			a := p[zz*pw]
			b := p[(zz+1)*pw]
			for xx := 0; xx < pw-1; xx++ {
				c := p[xx+1+zz*pw]
				d := p[xx+1+(zz+1)*pw]
				r := rng0
				r.init((px+xx)<<1, (pz+zz)<<1)
				oi := (xx << 1) + (zz<<1)*tw
				t[oi] = a
				t[oi+tw] = choose2(&r, a, b)
				t[oi+1] = choose2(&r, a, c)
				if fuzzy {
					t[oi+1+tw] = choose4(&r, a, c, b, d)
				} else {
					t[oi+1+tw] = modeOrRandom115(&r, a, c, b, d)
				}
				a = c
				b = d
			}
		}
		out := make([]int, w*h)
		ox := x & 1
		oz := z & 1
		for zz := 0; zz < h; zz++ {
			copy(out[zz*w:(zz+1)*w], t[(zz+oz)*tw+ox:(zz+oz)*tw+ox+w])
		}
		return out
	}}
}

func zoomMany115(seed uint64, parent layer115, base int64, count int) layer115 {

	zoomSeed := base + 1
	for i := 0; i < count; i++ {
		parent = zoomLayer115(seed, zoomSeed, parent, false)
	}
	return parent
}

func zoomManyUninitialized115(parent layer115, base int64, count int) layer115 {
	zoomSeed := base + 1
	for i := 0; i < count; i++ {
		parent = zoomLayerUninitialized115(zoomSeed, parent, false)
	}
	return parent
}

func addIslandLayer115(seed uint64, base int64, parent layer115) layer115 {
	rng0 := newLayerRNG115(base, seed)
	return funcLayer115{func(x, z, w, h int) []int {
		p := parent.area(x-1, z-1, w+2, h+2)
		pw := w + 2
		out := make([]int, w*h)
		for dz := 0; dz < h; dz++ {
			for dx := 0; dx < w; dx++ {
				nw := p[dx+dz*pw]
				ne := p[dx+2+dz*pw]
				sw := p[dx+(dz+2)*pw]
				se := p[dx+2+(dz+2)*pw]
				c := p[dx+1+(dz+1)*pw]
				r := rng0
				r.init(x+dx, z+dz)
				if c == 0 && (nw != 0 || ne != 0 || sw != 0 || se != 0) {
					chosen := 1
					n := 1
					for _, v := range []int{nw, ne, sw, se} {
						if v != 0 {
							if r.next(n) == 0 {
								chosen = v
							}
							n++
						}
					}
					if r.next(3) == 0 {
						out[dx+dz*w] = chosen
					} else if chosen == 4 {
						out[dx+dz*w] = 4
					}
				} else if c > 0 && (nw == 0 || ne == 0 || sw == 0 || se == 0) {
					if r.next(5) == 0 {
						if c == 4 {
							out[dx+dz*w] = 4
						} else {
							out[dx+dz*w] = 0
						}
					} else {
						out[dx+dz*w] = c
					}
				} else {
					out[dx+dz*w] = c
				}
			}
		}
		return out
	}}
}

func removeTooMuchOcean115(seed uint64, parent layer115) layer115 {
	rng0 := newLayerRNG115(2, seed)
	return funcLayer115{func(x, z, w, h int) []int {
		p := parent.area(x-1, z-1, w+2, h+2)
		pw := w + 2
		out := make([]int, w*h)
		for dz := 0; dz < h; dz++ {
			for dx := 0; dx < w; dx++ {
				c := p[dx+1+(dz+1)*pw]
				if c == 0 && p[dx+1+dz*pw] == 0 && p[dx+1+(dz+2)*pw] == 0 && p[dx+(dz+1)*pw] == 0 && p[dx+2+(dz+1)*pw] == 0 {
					r := rng0
					r.init(x+dx, z+dz)
					if r.next(2) == 0 {
						c = 1
					}
				}
				out[dx+dz*w] = c
			}
		}
		return out
	}}
}

func addSnow115(seed uint64, parent layer115) layer115 {
	rng0 := newLayerRNG115(2, seed)
	return funcLayer115{func(x, z, w, h int) []int {
		p := parent.area(x-1, z-1, w+2, h+2)
		pw := w + 2
		out := make([]int, w*h)
		for dz := 0; dz < h; dz++ {
			for dx := 0; dx < w; dx++ {
				v := p[(dx+1)+(dz+1)*pw]
				i := dx + dz*w
				if v == 0 {
					continue
				}
				r := rng0
				r.init(x+dx, z+dz)
				q := r.next(6)
				if q == 0 {
					out[i] = 4
				} else if q <= 1 {
					out[i] = 3
				} else {
					out[i] = 1
				}
			}
		}
		return out
	}}
}

func addEdge115(seed uint64, base int64, parent layer115, mode int) layer115 {
	rng0 := newLayerRNG115(base, seed)
	return funcLayer115{func(x, z, w, h int) []int {
		if mode == 2 {
			p := parent.area(x, z, w, h)
			out := append([]int(nil), p...)
			for i, c := range p {
				if c != 0 {
					dx := i % w
					dz := i / w
					r := rng0
					r.init(x+dx, z+dz)
					if r.next(13) == 0 {
						out[i] = c | ((1 + r.next(15)) << 8)
					}
				}
			}
			return out
		}
		p := parent.area(x-1, z-1, w+2, h+2)
		pw := w + 2
		out := make([]int, w*h)
		for dz := 0; dz < h; dz++ {
			for dx := 0; dx < w; dx++ {
				c := p[dx+1+(dz+1)*pw]
				n := p[dx+1+dz*pw]
				s := p[dx+1+(dz+2)*pw]
				west := p[dx+(dz+1)*pw]
				east := p[dx+2+(dz+1)*pw]
				if mode == 0 && c == 1 && (n == 3 || n == 4 || s == 3 || s == 4 || west == 3 || west == 4 || east == 3 || east == 4) {
					c = 2
				}
				if mode == 1 && c == 4 && (n == 1 || n == 2 || s == 1 || s == 2 || west == 1 || west == 2 || east == 1 || east == 2) {
					c = 3
				}
				out[dx+dz*w] = c
			}
		}
		return out
	}}
}

func addMushroom115(seed uint64, parent layer115) layer115 {
	rng0 := newLayerRNG115(5, seed)
	return funcLayer115{func(x, z, w, h int) []int {
		p := parent.area(x-1, z-1, w+2, h+2)
		pw := w + 2
		out := make([]int, w*h)
		for dz := 0; dz < h; dz++ {
			for dx := 0; dx < w; dx++ {
				c := p[dx+1+(dz+1)*pw]
				if c == 0 && p[dx+dz*pw] == 0 && p[dx+2+dz*pw] == 0 && p[dx+(dz+2)*pw] == 0 && p[dx+2+(dz+2)*pw] == 0 {
					r := rng0
					r.init(x+dx, z+dz)
					if r.next(100) == 0 {
						c = int(BiomeMushroomIsland)
					}
				}
				out[dx+dz*w] = c
			}
		}
		return out
	}}
}

func deepOcean115(parent layer115) layer115 {
	return funcLayer115{func(x, z, w, h int) []int {
		p := parent.area(x-1, z-1, w+2, h+2)
		pw := w + 2
		out := make([]int, w*h)
		for dz := 0; dz < h; dz++ {
			for dx := 0; dx < w; dx++ {
				c := p[dx+1+(dz+1)*pw]
				if c == 0 {
					n := 0
					if p[dx+1+dz*pw] == 0 {
						n++
					}
					if p[dx+1+(dz+2)*pw] == 0 {
						n++
					}
					if p[dx+(dz+1)*pw] == 0 {
						n++
					}
					if p[dx+2+(dz+1)*pw] == 0 {
						n++
					}
					if n > 3 {
						c = int(BiomeDeepOcean)
					}
				}
				out[dx+dz*w] = c
			}
		}
		return out
	}}
}

func riverInit115(seed uint64, parent layer115) layer115 {
	rng0 := newLayerRNG115(100, seed)
	return funcLayer115{func(x, z, w, h int) []int {
		p := parent.area(x, z, w, h)
		out := make([]int, len(p))
		for i, v := range p {
			if v > 0 {
				r := rng0
				r.init(x+i%w, z+i/w)
				out[i] = r.next(299999) + 2
			}
		}
		return out
	}}
}

var (
	biomeInitWarm115   = []int{2, 2, 2, 35, 35, 1}
	biomeInitMedium115 = []int{4, 29, 3, 1, 1, 1, 27, 6}
	biomeInitCold115   = []int{4, 3, 5, 1}
	biomeInitIce115    = []int{12, 12, 12, 30}
)

func biomeInit115(seed uint64, parent layer115) layer115 {
	rng0 := newLayerRNG115(200, seed)
	warm := biomeInitWarm115
	medium := biomeInitMedium115
	cold := biomeInitCold115
	ice := biomeInitIce115
	return funcLayer115{func(x, z, w, h int) []int {
		p := parent.area(x, z, w, h)
		out := make([]int, len(p))
		for i, raw := range p {
			dx, dz := i%w, i/w
			r := rng0
			r.init(x+dx, z+dz)
			special := (raw & 0xf00) >> 8
			c := raw &^ 0xf00
			if isOcean115(c) || c == 14 {
				out[i] = c
				continue
			}
			switch c {
			case 1:
				if special > 0 {
					if r.next(3) == 0 {
						out[i] = 39
					} else {
						out[i] = 38
					}
				} else {
					out[i] = warm[r.next(len(warm))]
				}
			case 2:
				if special > 0 {
					out[i] = 21
				} else {
					out[i] = medium[r.next(len(medium))]
				}
			case 3:
				if special > 0 {
					out[i] = 32
				} else {
					out[i] = cold[r.next(len(cold))]
				}
			case 4:
				out[i] = ice[r.next(len(ice))]
			default:
				out[i] = 14
			}
		}
		return out
	}}
}

func isOcean115(b int) bool { return b == 0 || b == 24 || b == 10 }
func isSnowy115(b int) bool {
	return b == 10 || b == 11 || b == 12 || b == 13 || b == 26 || b == 30 || b == 31
}
func isJungle115(b int) bool         { return b == 21 || b == 22 || b == 23 || b == 149 || b == 151 }
func jungleCompatible115(b int) bool { return isJungle115(b) || b == 4 || b == 5 || isOcean115(b) }
func isMesa115(b int) bool           { return b == 37 || b == 38 || b == 39 || b == 165 || b == 166 || b == 167 }

func biomeEdge115(parent layer115) layer115 {
	return funcLayer115{func(x, z, w, h int) []int {
		p := parent.area(x-1, z-1, w+2, h+2)
		pw := w + 2
		out := make([]int, w*h)
		for dz := 0; dz < h; dz++ {
			for dx := 0; dx < w; dx++ {
				c := p[dx+1+(dz+1)*pw]
				ns := []int{p[dx+1+dz*pw], p[dx+1+(dz+2)*pw], p[dx+(dz+1)*pw], p[dx+2+(dz+1)*pw]}
				all := func(fn func(int) bool) bool {
					for _, v := range ns {
						if !fn(v) {
							return false
						}
					}
					return true
				}
				if c == 3 && !all(func(v int) bool { return v == 3 || v == 34 || v == 20 }) {
					c = 20
				} else if (c == 38 || c == 39) && !all(func(v int) bool { return isMesa115(v) }) {
					c = 37
				} else if c == 32 && !all(func(v int) bool { return v == 32 || v == 33 || v == 5 }) {
					c = 5
				} else if c == 2 {
					for _, v := range ns {
						if v == 12 {
							c = 34
							break
						}
					}
				} else if c == 6 {
					for _, v := range ns {
						if v == 2 || v == 30 || v == 12 {
							c = 1
							break
						}
						if isJungle115(v) {
							c = 23
							break
						}
					}
				}
				out[dx+dz*w] = c
			}
		}
		return out
	}}
}

func riverFilter115(v int) int {
	if v >= 2 {
		return 2 + (v & 1)
	}
	return v
}
func riverLayer115(parent layer115) layer115 {
	return funcLayer115{func(x, z, w, h int) []int {
		p := parent.area(x-1, z-1, w+2, h+2)
		pw := w + 2
		out := make([]int, w*h)
		for dz := 0; dz < h; dz++ {
			for dx := 0; dx < w; dx++ {
				c := riverFilter115(p[dx+1+(dz+1)*pw])
				n := riverFilter115(p[dx+1+dz*pw])
				s := riverFilter115(p[dx+1+(dz+2)*pw])
				a := riverFilter115(p[dx+(dz+1)*pw])
				b := riverFilter115(p[dx+2+(dz+1)*pw])
				if c == n && c == s && c == a && c == b {
					out[dx+dz*w] = -1
				} else {
					out[dx+dz*w] = int(BiomeRiver)
				}
			}
		}
		return out
	}}
}

func hillsFor115(b int, r *layerRNG115) int {
	switch b {
	case 2:
		return 17
	case 4:
		return 18
	case 27:
		return 28
	case 29:
		return 1
	case 5:
		return 19
	case 32:
		return 33
	case 30:
		return 31
	case 1:
		if r.next(3) == 0 {
			return 18
		}
		return 4
	case 12:
		return 13
	case 21:
		return 22
	case 0:
		return 24
	case 3:
		return 34
	case 35:
		return 36
	case 38, 39:
		return 37
	case 24:
		if r.next(3) == 0 {
			if r.next(2) == 0 {
				return 1
			}
			return 4
		}
	}
	return b
}
func mutation115(b int) int {
	switch b {
	case 1:
		return 129
	case 2:
		return 130
	case 3:
		return 131
	case 4:
		return 132
	case 5:
		return 133
	case 6:
		return 134
	case 12:
		return 140
	case 21:
		return 149
	case 23:
		return 151
	case 27:
		return 155
	case 28:
		return 156
	case 29:
		return 157
	case 30:
		return 158
	case 32:
		return 160
	case 33:
		return 161
	case 34:
		return 162
	case 35:
		return 163
	case 36:
		return 164
	case 37:
		return 165
	case 38:
		return 166
	case 39:
		return 167
	}
	return b
}
func baseBiome115(b int) int {
	if b >= 128 {
		return b - 128
	}
	return b
}
func sameBiome115(a, b int) bool {
	if a == b {
		return true
	}
	aa, bb := baseBiome115(a), baseBiome115(b)
	if (aa == 38 || aa == 39) && (bb == 38 || bb == 39) {
		return true
	}
	return aa == bb
}

func regionHills115(seed uint64, parent, riverNoise layer115) layer115 {
	rng0 := newLayerRNG115(1000, seed)
	return funcLayer115{func(x, z, w, h int) []int {
		p := parent.area(x-1, z-1, w+2, h+2)
		rnoise := riverNoise.area(x-1, z-1, w+2, h+2)
		pw := w + 2
		out := make([]int, w*h)
		for dz := 0; dz < h; dz++ {
			for dx := 0; dx < w; dx++ {
				c := p[dx+1+(dz+1)*pw]
				rv := rnoise[dx+1+(dz+1)*pw]
				r := rng0
				r.init(x+dx, z+dz)
				flag := rv >= 2 && (rv-2)%29 == 0
				if c != 0 && rv >= 2 && (rv-2)%29 == 1 && c < 128 {
					out[dx+dz*w] = mutation115(c)
					continue
				}
				if r.next(3) != 0 && !flag {
					out[dx+dz*w] = c
					continue
				}
				hill := hillsFor115(c, &r)
				if flag && hill != c {
					hill = mutation115(hill)
				}
				if hill == c {
					out[dx+dz*w] = c
					continue
				}
				same := 0
				for _, v := range []int{p[dx+1+dz*pw], p[dx+1+(dz+2)*pw], p[dx+(dz+1)*pw], p[dx+2+(dz+1)*pw]} {
					if sameBiome115(v, c) {
						same++
					}
				}
				if same >= 3 {
					out[dx+dz*w] = hill
				} else {
					out[dx+dz*w] = c
				}
			}
		}
		return out
	}}
}

func rareBiome115(seed uint64, parent layer115) layer115 {
	rng0 := newLayerRNG115(1001, seed)
	return funcLayer115{func(x, z, w, h int) []int {
		p := parent.area(x, z, w, h)
		out := append([]int(nil), p...)
		for i, c := range p {
			r := rng0
			r.init(x+i%w, z+i/w)
			if c == 1 && r.next(57) == 0 {
				out[i] = 129
			}
		}
		return out
	}}
}

func shore115(parent layer115) layer115 {
	return funcLayer115{func(x, z, w, h int) []int {
		p := parent.area(x-1, z-1, w+2, h+2)
		pw := w + 2
		out := make([]int, w*h)
		for dz := 0; dz < h; dz++ {
			for dx := 0; dx < w; dx++ {
				c := p[dx+1+(dz+1)*pw]
				ns := []int{p[dx+1+dz*pw], p[dx+1+(dz+2)*pw], p[dx+(dz+1)*pw], p[dx+2+(dz+1)*pw]}
				nearOcean := false
				for _, v := range ns {
					if isOcean115(v) {
						nearOcean = true
					}
				}
				if c == 14 {
					if nearOcean {
						c = 15
					}
				} else if isJungle115(c) {
					ok := true
					for _, v := range ns {
						if !jungleCompatible115(v) {
							ok = false
						}
					}
					if !ok {
						c = 23
					} else if nearOcean {
						c = 16
					}
				} else if c == 3 || c == 34 || c == 20 {
					if nearOcean {
						c = 25
					}
				} else if isSnowy115(c) {
					if nearOcean {
						c = 26
					}
				} else if isMesa115(c) {
					if nearOcean {
						c = 16
					} else {
						for _, v := range ns {
							if !isMesa115(v) && !isOcean115(v) {
								c = 2
								break
							}
						}
					}
				} else if !isOcean115(c) && c != 7 && c != 6 && nearOcean {
					c = 16
				}
				out[dx+dz*w] = c
			}
		}
		return out
	}}
}

func smoothLayer115(seed uint64, parent layer115) layer115 {
	rng0 := newLayerRNG115(1000, seed)
	return funcLayer115{func(x, z, w, h int) []int {
		p := parent.area(x-1, z-1, w+2, h+2)
		pw := w + 2
		out := make([]int, w*h)
		for dz := 0; dz < h; dz++ {
			for dx := 0; dx < w; dx++ {
				w0 := p[dx+(dz+1)*pw]
				e := p[dx+2+(dz+1)*pw]
				n := p[dx+1+dz*pw]
				s := p[dx+1+(dz+2)*pw]
				c := p[dx+1+(dz+1)*pw]
				if w0 == e && n == s {
					r := rng0
					r.init(x+dx, z+dz)
					c = choose2(&r, w0, n)
				} else if w0 == e {
					c = w0
				} else if n == s {
					c = n
				}
				out[dx+dz*w] = c
			}
		}
		return out
	}}
}

func riverMix115(biomes, rivers layer115) layer115 {
	return funcLayer115{func(x, z, w, h int) []int {
		b := biomes.area(x, z, w, h)
		r := rivers.area(x, z, w, h)
		out := make([]int, len(b))
		for i, c := range b {
			if isOcean115(c) {
				out[i] = c
			} else if r[i] >= 0 {
				if c == 12 {
					out[i] = 11
				} else if c == 14 || c == 15 {
					out[i] = 15
				} else {
					out[i] = r[i]
				}
			} else {
				out[i] = c
			}
		}
		return out
	}}
}

func voronoi115(seed uint64, parent layer115) layer115 {
	rng0 := newLayerRNG115(10, seed)
	return funcLayer115{func(x, z, w, h int) []int {
		x0, z0 := x-2, z-2
		px, pz := x0>>2, z0>>2
		pw, ph := (w>>2)+3, (h>>2)+3
		p := parent.area(px, pz, pw, ph)
		tw, th := (pw-1)*4, (ph-1)*4
		t := make([]int, tw*th)
		for zz := 0; zz < ph-1; zz++ {
			a := p[zz*pw]
			b := p[(zz+1)*pw]
			for xx := 0; xx < pw-1; xx++ {
				c := p[xx+1+zz*pw]
				d := p[xx+1+(zz+1)*pw]
				offs := func(gx, gz int) (float64, float64) {
					r := rng0
					r.init(gx<<2, gz<<2)
					return (float64(r.next(1024))/1024.0 - 0.5) * 3.6, (float64(r.next(1024))/1024.0 - 0.5) * 3.6
				}
				ax, az := offs(px+xx, pz+zz)
				cx, cz := offs(px+xx+1, pz+zz)
				bx, bz := offs(px+xx, pz+zz+1)
				dxo, dzo := offs(px+xx+1, pz+zz+1)
				cx += 4
				bx += 0
				bz += 4
				dxo += 4
				dzo += 4
				for iz := 0; iz < 4; iz++ {
					for ix := 0; ix < 4; ix++ {
						fx, fz := float64(ix), float64(iz)
						da := (fx-ax)*(fx-ax) + (fz-az)*(fz-az)
						dc := (fx-cx)*(fx-cx) + (fz-cz)*(fz-cz)
						db := (fx-bx)*(fx-bx) + (fz-bz)*(fz-bz)
						dd := (fx-dxo)*(fx-dxo) + (fz-dzo)*(fz-dzo)
						v := a
						if dc < da && dc < db && dc < dd {
							v = c
						} else if db < da && db < dc && db < dd {
							v = b
						} else if dd < da && dd < dc && dd < db {
							v = d
						}
						t[(xx*4+ix)+(zz*4+iz)*tw] = v
					}
				}
				a = c
				b = d
			}
		}
		out := make([]int, w*h)
		ox := x0 & 3
		oz := z0 & 3
		for zz := 0; zz < h; zz++ {
			copy(out[zz*w:(zz+1)*w], t[(zz+oz)*tw+ox:(zz+oz)*tw+ox+w])
		}
		return out
	}}
}

type biomeLayers115 struct{ raw, zoomed layer115 }

func newBiomeLayers115(seed int64) biomeLayers115 {
	worldSeed := uint64(uint32(seed))
	island := islandLayer115(worldSeed)
	island = zoomLayer115(worldSeed, 2000, island, true)
	island = addIslandLayer115(worldSeed, 1, island)
	island = zoomLayer115(worldSeed, 2001, island, false)
	island = addIslandLayer115(worldSeed, 2, island)
	island = addIslandLayer115(worldSeed, 50, island)
	island = addIslandLayer115(worldSeed, 70, island)
	island = removeTooMuchOcean115(worldSeed, island)
	island = addSnow115(worldSeed, island)
	island = addIslandLayer115(worldSeed, 3, island)
	island = addEdge115(worldSeed, 2, island, 0)
	island = addEdge115(worldSeed, 2, island, 1)
	island = addEdge115(worldSeed, 3, island, 2)
	island = zoomLayer115(worldSeed, 2002, island, false)
	island = zoomLayer115(worldSeed, 2003, island, false)
	island = addIslandLayer115(worldSeed, 4, island)
	island = addMushroom115(worldSeed, island)
	island = deepOcean115(island)

	riverBase := zoomMany115(worldSeed, island, 1000, 0)
	riverBase = riverInit115(worldSeed, riverBase)
	hillsNoise := zoomManyUninitialized115(riverBase, 1000, 2)

	biomes := biomeInit115(worldSeed, island)
	biomes = zoomMany115(worldSeed, biomes, 1000, 2)
	biomes = biomeEdge115(biomes)
	biomes = regionHills115(worldSeed, biomes, hillsNoise)
	biomes = rareBiome115(worldSeed, biomes)
	for i := 0; i < 4; i++ {
		biomes = zoomLayer115(worldSeed, 1000+int64(i), biomes, false)
		if i == 0 {
			biomes = addIslandLayer115(worldSeed, 3, biomes)
		}
		if i == 1 {
			biomes = shore115(biomes)
		}
	}
	biomes = smoothLayer115(worldSeed, biomes)

	rivers := zoomMany115(worldSeed, riverBase, 1000, 2)
	rivers = zoomMany115(worldSeed, rivers, 1000, 4)
	rivers = riverLayer115(rivers)
	rivers = smoothLayer115(worldSeed, rivers)
	mixed := riverMix115(biomes, rivers)
	return biomeLayers115{raw: mixed, zoomed: voronoi115(worldSeed, mixed)}
}
