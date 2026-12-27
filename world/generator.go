//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package world

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"sync"
)

type Generator interface {
	Name() string
	Version() int32
	Seed() int64
	Generate(c *Chunk)
	Populate(w *World, cx, cz int32)
}

type flatGenerator struct{ seed int64 }
type normalGenerator struct {
	seed int64
	once sync.Once
	v115 *vanillaGenerator115
}

func (g flatGenerator) Name() string   { return "flat" }
func (g flatGenerator) Version() int32 { return 1 }
func (g flatGenerator) Seed() int64    { return g.seed }
func (g flatGenerator) Generate(c *Chunk) {
	generateFlat(c)
}
func (g flatGenerator) Populate(_ *World, _, _ int32) {}

type importedFlatGenerator struct {
	seed   int64
	layers []byte
}

func (g importedFlatGenerator) Name() string                  { return "flat" }
func (g importedFlatGenerator) Version() int32                { return 1 }
func (g importedFlatGenerator) Seed() int64                   { return g.seed }
func (g importedFlatGenerator) Populate(_ *World, _, _ int32) {}
func (g importedFlatGenerator) Generate(c *Chunk) {
	layers := g.layers
	if len(layers) == 0 {
		layers = []byte{BlockBedrock, BlockDirt, BlockDirt, BlockGrass}
	}
	for x := 0; x < 16; x++ {
		for z := 0; z < 16; z++ {
			for y, id := range layers {
				if y >= Height {
					break
				}
				c.blocks[blockIndex(x, y, z)] = id
			}
			c.setBiome(x, z, BiomePlains)
		}
	}
}

func NewImportedFlatGenerator(seed int64, layers []byte) Generator {
	cpy := append([]byte(nil), layers...)
	return importedFlatGenerator{seed: seed, layers: cpy}
}

func readVanillaFlatLayers(db *levelDBSnapshot) ([]byte, error) {
	const key = "game_flatworldlayers"
	v, ok, err := db.Get([]byte(key))
	if err != nil {
		return nil, err
	}
	if !ok || len(v) == 0 {
		return []byte{BlockBedrock, BlockDirt, BlockDirt, BlockGrass}, nil
	}
	var ids []int
	if err := json.Unmarshal(v, &ids); err != nil {
		return nil, fmt.Errorf("%s=%q: %w", key, string(v), err)
	}
	out := make([]byte, 0, len(ids))
	for _, id := range ids {
		if id < 0 || id > 255 {
			return nil, fmt.Errorf("%s contains block id %d", key, id)
		}
		out = append(out, byte(id))
	}
	return out, nil
}

func (g *normalGenerator) Name() string   { return "normal" }
func (g *normalGenerator) Version() int32 { return 15 }
func (g *normalGenerator) Seed() int64    { return g.seed }
func (g *normalGenerator) impl() *vanillaGenerator115 {
	g.once.Do(func() { g.v115 = newVanillaGenerator115(g.seed) })
	return g.v115
}
func (g *normalGenerator) Generate(c *Chunk) {
	g.impl().generate(c)
}
func (g *normalGenerator) Populate(w *World, cx, cz int32) {
	populateNormalV2(w, g.seed, cx, cz)
}

func NewGenerator(name string, seed int64) Generator {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "flat":
		return flatGenerator{seed: seed}
	case "nether", "hell":
		return &netherGenerator115{seed: seed}
	default:
		return &normalGenerator{seed: seed}
	}
}

var generatorState = struct {
	sync.RWMutex
	g Generator
}{g: flatGenerator{seed: 12345}}

func SetGenerator(name string, seed int64) {
	g := NewGenerator(name, seed)
	generatorState.Lock()
	generatorState.g = g
	generatorState.Unlock()
	Default.SetGenerator(g)
}

func (w *World) Seed() int64 {
	if w == nil {
		return 0
	}
	w.mu.Lock()
	g := w.generator
	w.mu.Unlock()
	if g != nil {
		return g.Seed()
	}
	return defaultGenerator().Seed()
}

func defaultGenerator() Generator {
	generatorState.RLock()
	defer generatorState.RUnlock()
	return generatorState.g
}

const SeaLevel = 63

func noiseHash(seed int64, x, z int32) float64 {
	h := uint64(seed)*6364136223846793005 + 1442695040888963407
	h ^= uint64(uint32(x)) * 0x9E3779B97F4A7C15
	h = (h ^ (h >> 27)) * 0x94D049BB133111EB
	h ^= uint64(uint32(z)) * 0xC2B2AE3D27D4EB4F
	h ^= h >> 31
	return float64(h%1000000) / 1000000.0
}

func smooth(t float64) float64 { return t * t * (3 - 2*t) }

func valueNoise(seed int64, x, z float64) float64 {
	fx := math.Floor(x)
	fz := math.Floor(z)
	xi := int32(fx)
	zi := int32(fz)
	u := smooth(x - fx)
	v := smooth(z - fz)
	n00 := noiseHash(seed, xi, zi)
	n10 := noiseHash(seed, xi+1, zi)
	n01 := noiseHash(seed, xi, zi+1)
	n11 := noiseHash(seed, xi+1, zi+1)
	top := n00*(1-u) + n10*u
	bottom := n01*(1-u) + n11*u
	return top*(1-v) + bottom*v
}

func fbm(seed int64, x, z float64, octaves int, scale float64) float64 {
	total := 0.0
	amp := 1.0
	freq := 1.0 / scale
	norm := 0.0
	for i := 0; i < octaves; i++ {
		total += valueNoise(seed+int64(i)*7919, x*freq, z*freq) * amp
		norm += amp
		amp *= 0.5
		freq *= 2
	}
	if norm == 0 {
		return 0
	}
	return total / norm
}

func signedFBM(seed int64, x, z float64, octaves int, scale float64) float64 {
	return fbm(seed, x, z, octaves, scale)*2 - 1
}

func generateFlat(c *Chunk) {
	for x := 0; x < 16; x++ {
		for z := 0; z < 16; z++ {
			for y := 0; y < Height; y++ {
				var id byte
				switch {
				case y == 0:
					id = BlockBedrock
				case y < GroundLevel:
					id = BlockDirt
				case y == GroundLevel:
					id = BlockGrass
				default:
					id = BlockAir
				}
				c.blocks[blockIndex(x, y, z)] = id
			}
			c.setBiome(x, z, BiomePlains)
		}
	}
}
