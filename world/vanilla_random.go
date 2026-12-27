//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package world

type mtRandom struct {
	mt    [624]uint32
	index int
}

func newMTRandom(seed uint32) *mtRandom {
	r := &mtRandom{}
	r.Seed(seed)
	return r
}

func (r *mtRandom) Seed(seed uint32) {
	r.mt[0] = seed
	for i := 1; i < len(r.mt); i++ {
		v := r.mt[i-1] ^ (r.mt[i-1] >> 30)
		r.mt[i] = 1812433253*v + uint32(i)
	}
	r.index = 624
}

func (r *mtRandom) twist() {
	const matrixA uint32 = 0x9908b0df
	for i := 0; i < 624; i++ {
		y := (r.mt[i] & 0x80000000) | (r.mt[(i+1)%624] & 0x7fffffff)
		r.mt[i] = r.mt[(i+397)%624] ^ (y >> 1)
		if y&1 != 0 {
			r.mt[i] ^= matrixA
		}
	}
	r.index = 0
}

func (r *mtRandom) Uint32() uint32 {
	if r.index >= 624 {
		r.twist()
	}
	y := r.mt[r.index]
	r.index++
	y ^= y >> 11
	y ^= (y << 7) & 0x9d2c5680
	y ^= (y << 15) & 0xefc60000
	y ^= y >> 18
	return y
}

func (r *mtRandom) Int31() int32 { return int32(r.Uint32() >> 1) }

func (r *mtRandom) Intn(n int) int {
	if n <= 0 {
		return 0
	}
	return int(r.Uint32() % uint32(n))
}

func (r *mtRandom) Bool() bool { return r.Uint32()&1 != 0 }

func (r *mtRandom) Float32() float32 {
	return float32(float64(r.Uint32()) * (1.0 / 4294967296.0))
}

func (r *mtRandom) Float64() float64 {

	return float64(r.Uint32()) * (1.0 / 4294967296.0)
}

func (r *mtRandom) Int64() int64 {
	return int64(uint64(r.Uint32())<<32 | uint64(r.Uint32()))
}

func populationRandom115(seed int64, cx, cz int32) *mtRandom {
	root := newMTRandom(uint32(seed))
	xMul := (root.Uint32() >> 1) | 1
	zMul := (root.Uint32() >> 1) | 1
	chunkSeed := uint32(cx)*xMul + uint32(cz)*zMul
	chunkSeed ^= uint32(seed)
	return newMTRandom(chunkSeed)
}

func populationSeed115(seed int64, cx, cz int32) uint32 {
	root := newMTRandom(uint32(seed))
	xMul := (root.Uint32() >> 1) | 1
	zMul := (root.Uint32() >> 1) | 1
	return uint32(cx)*xMul + uint32(cz)*zMul ^ uint32(seed)
}
