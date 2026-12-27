//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package world

import "math"

const mesaPlainBand115 byte = 16

type mesaSurface115 struct {
	bands      [64]byte
	bandOffset *perlinSimplexNoise115
	pillar     *perlinSimplexNoise115
	pillarRoof *perlinSimplexNoise115
}

func newMesaSurface115(seed uint32) mesaSurface115 {
	var m mesaSurface115
	m.generateBands(seed)

	r := newMTRandom(seed)
	m.pillar = newPerlinSimplexNoise115(r, 4)
	m.pillarRoof = newPerlinSimplexNoise115(r, 1)
	return m
}

func (m *mesaSurface115) generateBands(seed uint32) {
	for i := range m.bands {
		m.bands[i] = mesaPlainBand115
	}

	r := newMTRandom(seed)
	m.bandOffset = newPerlinSimplexNoise115(r, 1)

	for i := 0; i < len(m.bands); {
		i += r.Intn(5) + 1
		if i < len(m.bands) {
			m.bands[i] = 1
		}
		i++
	}

	m.scatterBands(r, r.Intn(4)+2, 4, 1)
	m.scatterBands(r, r.Intn(4)+2, 12, 2)
	m.scatterBands(r, r.Intn(4)+2, 14, 1)

	count := r.Intn(3) + 3
	pos := 0
	for i := 0; i < count; i++ {
		pos += r.Intn(16) + 4
		if pos >= len(m.bands) {
			continue
		}
		m.bands[pos] = 0
		if pos > 1 && r.Uint32()&0x08000000 != 0 {
			m.bands[pos-1] = 8
		}
		if pos < len(m.bands)-1 && r.Uint32()&0x08000000 != 0 {
			m.bands[pos+1] = 8
		}
	}
}

func (m *mesaSurface115) scatterBands(r *mtRandom, count int, meta byte, minWidth int) {
	for i := 0; i < count; i++ {
		width := r.Intn(3) + minWidth
		start := r.Intn(64)
		end := start + width
		if end > len(m.bands) {
			end = len(m.bands)
		}
		for j := start; j < end; j++ {
			m.bands[j] = meta
		}
	}
}

func simplexValueF32115(p *perlinSimplexNoise115, x, z float32) float32 {

	return float32(p.value2D(float64(x), float64(z)))
}

func (m *mesaSurface115) bandAt(x, y, z int) byte {
	const inv512 = float32(1.0 / 512.0)
	n := simplexValueF32115(m.bandOffset, float32(x)*inv512, float32(z)*inv512)
	offset := int(math.RoundToEven(float64(float32(n * 2))))
	idx := (y + offset) % len(m.bands)
	if idx < 0 {
		idx += len(m.bands)
	}
	return m.bands[idx]
}

func mesaFlags115(id byte) (bryce, forest bool) {
	switch id {
	case 165:
		bryce = true
	case byte(BiomeMesaPlateauF), 166:
		forest = true
	}
	return bryce, forest
}

func (m *mesaSurface115) pillarHeight(worldX, worldZ int, surfaceNoise float32, bryce bool) int {
	if !bryce {
		return 0
	}

	x := float32(worldX)
	z := float32(worldZ)
	pillar := simplexValueF32115(m.pillar, x*0.25, z*0.25)
	d := float32(math.Abs(float64(surfaceNoise)))
	if pillar < d {
		d = pillar
	}
	if d <= 0 {
		return 0
	}

	const inv512 = float32(1.0 / 512.0)
	roof := simplexValueF32115(m.pillarRoof, x*inv512, z*inv512)
	roof = float32(math.Abs(float64(roof)))
	cap := float32(math.Ceil(float64(float32(roof*50)))) + 14
	height := float32(d * d * 2.5)
	if height > cap {
		height = cap
	}
	return int(float32(height + 64))
}

func setMesaBand115(c *Chunk, x, y, z int, band byte) {
	if band <= 15 {
		c.setBlock(x, y, z, BlockStainedClay, band)
		return
	}
	c.setBlock(x, y, z, BlockHardenedClay, 0)
}

func isMesaBryceReplaceable115(id byte) bool {

	return id == BlockAir || id == BlockWater || id == BlockWaterFlowing
}

func (m *mesaSurface115) buildSurface(c *Chunk, x, z, worldX, worldZ int, biomeID byte, surfaceNoise float64, r *mtRandom, seaLevel int) {
	bryce, forest := mesaFlags115(biomeID)

	bedrockDepth := 2 + int(r.Uint32()&3)
	for y := 0; y < bedrockDepth; y++ {
		c.setBlock(x, y, z, BlockBedrock, 0)
	}

	sn := float32(surfaceNoise)
	pillarY := m.pillarHeight(worldX, worldZ, sn, bryce)

	random01 := r.Float32()
	runDepth := int(float32(sn/3 + 3 + random01*0.25))
	bandGate := float32(math.Cos(float64(float32(sn * (float32(1.0/3.0) * float32(math.Pi))))))

	processedStone := 0
	run := -1
	topSequence := false
	workingTop := byte(BlockStainedClay)
	workingFiller := byte(BlockHardenedClay)

	for y := 127; y > 0; y-- {
		id := c.getBlock(x, y, z)
		if id == BlockBedrock {
			continue
		}

		if bryce && isMesaBryceReplaceable115(id) && y < pillarY {
			c.setBlock(x, y, z, BlockStone, 0)
			id = BlockStone
		}

		if processedStone > 14 {
			continue
		}
		if id == BlockAir {
			run = -1
			continue
		}
		if id != BlockStone {
			continue
		}

		if run == -1 {
			workingTop = BlockStainedClay
			workingFiller = BlockHardenedClay
			if runDepth <= 0 {
				workingTop = BlockAir
				workingFiller = BlockStone
			} else if y >= seaLevel-4 && y <= seaLevel+1 {
				workingTop = BlockStainedClay
				workingFiller = BlockHardenedClay
			}
			if y < seaLevel && workingTop == BlockAir {
				workingTop = BlockWater
			}

			run = runDepth
			if y > seaLevel {
				run += y - seaLevel
			}

			switch {
			case y < seaLevel-1:

				if workingFiller == BlockStainedClay {
					c.setBlock(x, y, z, workingFiller, 1)
				} else {
					c.setBlock(x, y, z, workingFiller, 0)
				}
				topSequence = false

			case forest && y > 86+runDepth*2:
				if bandGate > 0 {
					c.setBlock(x, y, z, BlockDirt, 1)
				} else {
					c.setBlock(x, y, z, BlockGrass, 0)
				}
				topSequence = false

			case y > seaLevel+3:

				band := byte(1)
				if y >= 64 && y <= 127 {
					if bandGate > 0 {
						band = mesaPlainBand115
					} else {
						band = m.bandAt(worldX, y, worldZ)
					}
				}
				setMesaBand115(c, x, y, z, band)
				topSequence = false

			default:

				c.setBlock(x, y, z, BlockSand, 1)
				topSequence = true
			}
		} else if run > 0 {
			run--
			if topSequence {
				c.setBlock(x, y, z, BlockStainedClay, 1)
			} else {
				setMesaBand115(c, x, y, z, m.bandAt(worldX, y, worldZ))
			}
		}
		processedStone++
	}
}
