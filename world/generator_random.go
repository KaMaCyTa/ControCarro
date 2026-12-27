//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package world

type genRand struct {
	state uint64
}

func newGenRand(seed int64, salt uint64, x, z int32) *genRand {
	s := uint64(seed) ^ salt
	s ^= uint64(uint32(x))*0x9E3779B97F4A7C15 ^ uint64(uint32(z))*0xC2B2AE3D27D4EB4F
	s += 0x9E3779B97F4A7C15
	return &genRand{state: s}
}

func (r *genRand) Uint64() uint64 {
	r.state += 0x9E3779B97F4A7C15
	z := r.state
	z = (z ^ (z >> 30)) * 0xBF58476D1CE4E5B9
	z = (z ^ (z >> 27)) * 0x94D049BB133111EB
	return z ^ (z >> 31)
}

func (r *genRand) Intn(n int) int {
	if n <= 1 {
		return 0
	}
	return int(r.Uint64() % uint64(n))
}

func (r *genRand) Range(min, max int32) int32 {
	if max <= min {
		return min
	}
	return min + int32(r.Uint64()%uint64(max-min+1))
}

func (r *genRand) Float64() float64 {
	return float64(r.Uint64()>>11) * (1.0 / (1 << 53))
}

func (r *genRand) Bool(chanceNumerator, chanceDenominator int) bool {
	if chanceDenominator <= 0 || chanceNumerator <= 0 {
		return false
	}
	if chanceNumerator >= chanceDenominator {
		return true
	}
	return r.Intn(chanceDenominator) < chanceNumerator
}
