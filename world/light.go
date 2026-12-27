//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package world

const blockLightHalo = 15

func lightEmission(id byte) byte {
	switch id {
	case 10, 11:
		return 15
	case 50:
		return 14
	case 51:
		return 15
	case 62:
		return 13
	case 74:
		return 9
	case 76:
		return 7
	case 89:
		return 15
	case 90:
		return 11
	case 91:
		return 15
	case 117:
		return 1
	case 124:
		return 15
	case 138:
		return 15
	case 169:
		return 15
	case 198:
		return 14
	case 213:
		return 3
	}
	return 0
}

func lightOpacity(id byte) byte {
	switch id {
	case 0,
		6, 26, 27, 28, 30, 31, 32, 34, 37, 38, 39, 40, 44,
		50, 51, 52, 53, 54, 55, 59, 60, 63, 64, 65, 66, 67, 68, 69,
		70, 71, 72, 75, 76, 77, 78, 81, 83, 90, 93, 94, 96, 106,
		85, 89, 92, 101, 103, 104, 105, 107, 108, 109, 111, 113, 114, 115, 116,
		117, 118, 126, 127, 128, 130, 131, 132, 134, 135, 136, 138, 139, 140, 141, 142,
		143, 144, 146, 147, 148, 149, 150, 151, 154, 156, 158, 163, 164, 167, 169,
		171, 175, 176, 177, 178, 183, 184, 185, 186, 187, 193, 194, 195,
		196, 197, 198, 203, 208, 218, 240, 244:
		return 1
	case 8, 9:
		return 2
	case 10, 11:
		return 1
	case BlockLeaves, BlockLeaves2:
		return 2
	case BlockIce:

		return 3
	case 20, 95, 102, 160:
		return 1
	}
	return 15
}

func (c *Chunk) recountLightSources() {
	c.lightSources = 0
	for _, id := range c.blocks {
		if lightEmission(id) > 0 {
			c.lightSources++
		}
	}
}

type lightNode struct {
	x, y, z int
}

func propagateBlockLight(blocks []byte, width, depth, height int) []byte {
	levels := make([]byte, len(blocks))
	queue := make([]lightNode, 0, 256)
	index := func(x, y, z int) int { return (y*depth+z)*width + x }

	for y := 0; y < height; y++ {
		for z := 0; z < depth; z++ {
			for x := 0; x < width; x++ {
				i := index(x, y, z)
				level := lightEmission(blocks[i])
				if level == 0 {
					continue
				}
				levels[i] = level
				queue = append(queue, lightNode{x: x, y: y, z: z})
			}
		}
	}

	dirs := [...]lightNode{{x: 1}, {x: -1}, {y: 1}, {y: -1}, {z: 1}, {z: -1}}
	for head := 0; head < len(queue); head++ {
		n := queue[head]
		cur := levels[index(n.x, n.y, n.z)]
		if cur <= 1 {
			continue
		}
		for _, d := range dirs {
			nx, ny, nz := n.x+d.x, n.y+d.y, n.z+d.z
			if nx < 0 || nx >= width || nz < 0 || nz >= depth || ny < 0 || ny >= height {
				continue
			}
			i := index(nx, ny, nz)
			opacity := lightOpacity(blocks[i])
			if opacity >= 15 {
				continue
			}
			if cur <= opacity {
				continue
			}
			next := cur - opacity
			if next <= levels[i] {
				continue
			}
			levels[i] = next
			queue = append(queue, lightNode{x: nx, y: ny, z: nz})
		}
	}
	return levels
}

func (c *Chunk) buildBlockLight(subChunks int) []byte {
	if subChunks <= 0 {
		return nil
	}
	height := subChunks * 16
	blocks := make([]byte, 16*16*height)
	index := func(x, y, z int) int { return (y*16+z)*16 + x }
	for y := 0; y < height; y++ {
		for z := 0; z < 16; z++ {
			for x := 0; x < 16; x++ {
				blocks[index(x, y, z)] = c.getBlock(x, y, z)
			}
		}
	}
	levels := propagateBlockLight(blocks, 16, 16, height)
	return packCenterBlockLight(levels, 16, 16, height, 0, 0, subChunks)
}

func packCenterBlockLight(levels []byte, width, depth, height, offsetX, offsetZ, subChunks int) []byte {
	packed := make([]byte, subChunks*2048)
	index := func(x, y, z int) int { return (y*depth+z)*width + x }
	for y := 0; y < subChunks*16 && y < height; y++ {
		for z := 0; z < 16; z++ {
			for x := 0; x < 16; x++ {
				level := levels[index(offsetX+x, y, offsetZ+z)] & 0x0f
				if level == 0 {
					continue
				}
				idx, high := metaOffset(x, y, z)
				if high {
					packed[idx] = (packed[idx] & 0x0f) | (level << 4)
				} else {
					packed[idx] = (packed[idx] & 0xf0) | level
				}
			}
		}
	}
	return packed
}

func (w *World) buildBlockLightForChunk(cx, cz int32, subChunks int) []byte {
	if subChunks <= 0 {
		return nil
	}
	targetHeight := subChunks * 16
	height := targetHeight + blockLightHalo
	if height > Height {
		height = Height
	}
	width := 16 + blockLightHalo*2
	depth := width
	index := func(x, y, z int) int { return (y*depth+z)*width + x }

	minX := cx*16 - blockLightHalo
	minZ := cz*16 - blockLightHalo
	maxX := minX + int32(width) - 1
	maxZ := minZ + int32(depth) - 1

	type neighbour struct {
		c      *Chunk
		cx, cz int32
	}
	neighbours := make([]neighbour, 0, 9)
	hasSource := false
	for ncx := cx - 1; ncx <= cx+1; ncx++ {
		for ncz := cz - 1; ncz <= cz+1; ncz++ {
			nc := w.chunkFor(ncx, ncz)
			nc.mu.Lock()
			if nc.lightSources > 0 {
				hasSource = true
			}
			nc.mu.Unlock()
			neighbours = append(neighbours, neighbour{c: nc, cx: ncx, cz: ncz})
		}
	}
	if !hasSource {
		return make([]byte, subChunks*2048)
	}

	blocks := make([]byte, width*depth*height)
	for _, n := range neighbours {
		nc := n.c
		nc.mu.Lock()
		chunkMinX, chunkMinZ := n.cx*16, n.cz*16
		fromX, toX := chunkMinX, chunkMinX+15
		fromZ, toZ := chunkMinZ, chunkMinZ+15
		if fromX < minX {
			fromX = minX
		}
		if toX > maxX {
			toX = maxX
		}
		if fromZ < minZ {
			fromZ = minZ
		}
		if toZ > maxZ {
			toZ = maxZ
		}
		for y := 0; y < height; y++ {
			for wz := fromZ; wz <= toZ; wz++ {
				for wx := fromX; wx <= toX; wx++ {
					blocks[index(int(wx-minX), y, int(wz-minZ))] = nc.getBlock(int(wx&15), y, int(wz&15))
				}
			}
		}
		nc.mu.Unlock()
	}

	levels := propagateBlockLight(blocks, width, depth, height)
	return packCenterBlockLight(levels, width, depth, height, blockLightHalo, blockLightHalo, subChunks)
}

func lightingChanged(oldID, newID byte) bool {
	return lightEmission(oldID) != lightEmission(newID) || lightOpacity(oldID) != lightOpacity(newID)
}

func (w *World) invalidateLightingAround(cx, cz int32) {
	w.mu.Lock()
	chunks := make([]*Chunk, 0, 9)
	for dx := int32(-1); dx <= 1; dx++ {
		for dz := int32(-1); dz <= 1; dz++ {
			if c, ok := w.chunks[[2]int32{cx + dx, cz + dz}]; ok {
				chunks = append(chunks, c)
			}
		}
	}
	w.mu.Unlock()
	for _, c := range chunks {
		c.mu.Lock()
		c.encoded = nil
		c.mu.Unlock()
	}
}

func skyOpacity(id byte) byte {
	switch id {
	case BlockAir,
		6, 20, 26, 27, 28, 30, 31, 32, 34, 37, 38, 39, 40, 44, 50, 51, 52, 53, 54,
		55, 59, 60, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 75, 76, 77,
		78, 81, 83, 85, 89, 90, 92, 93, 94, 95, 96, 101, 102, 103, 104, 105, 106, 107,
		108, 109, 111, 113, 114, 115, 116, 117, 118, 127, 128, 130, 131,
		126, 132, 134, 135, 136, 138, 139, 140, 141, 142, 143, 144, 146, 147, 148, 149, 150, 151,
		154, 156, 158, 160, 163, 164, 167, 169, 171, 175, 176, 177, 178, 183, 184, 185,
		186, 187, 193, 194, 195, 196, 197, 198, 203, 208, 218, 240, 244:
		return 0
	case BlockWaterFlowing, BlockWater:
		return 2
	case BlockLeaves, BlockLeaves2:
		return 1
	case BlockIce:
		return 2
	case BlockLavaFlowing, BlockLava:
		return 1
	default:
		return 15
	}
}

func (c *Chunk) buildSkyLight(subChunks int) []byte {
	if subChunks <= 0 {
		return nil
	}
	height := subChunks * 16
	index := func(x, y, z int) int { return (y*16+z)*16 + x }
	levels := make([]byte, 16*16*height)
	queue := make([]lightNode, 0, 16*16*height/2)

	for z := 0; z < 16; z++ {
		for x := 0; x < 16; x++ {
			level := byte(15)
			for y := height - 1; y >= 0; y-- {
				opacity := skyOpacity(c.getBlock(x, y, z))
				if opacity >= 15 {
					level = 0
				} else if opacity > 0 {
					if level > opacity {
						level -= opacity
					} else {
						level = 0
					}
				}
				levels[index(x, y, z)] = level
				if level > 1 {
					queue = append(queue, lightNode{x: x, y: y, z: z})
				}
			}
		}
	}

	dirs := [...]lightNode{{x: 1}, {x: -1}, {y: 1}, {y: -1}, {z: 1}, {z: -1}}
	for head := 0; head < len(queue); head++ {
		n := queue[head]
		cur := levels[index(n.x, n.y, n.z)]
		if cur <= 1 {
			continue
		}
		for _, d := range dirs {
			nx, ny, nz := n.x+d.x, n.y+d.y, n.z+d.z
			if nx < 0 || nx >= 16 || nz < 0 || nz >= 16 || ny < 0 || ny >= height {
				continue
			}
			opacity := skyOpacity(c.getBlock(nx, ny, nz))
			if opacity >= 15 {
				continue
			}
			cost := opacity
			if cost < 1 {
				cost = 1
			}
			if cur <= cost {
				continue
			}
			next := cur - cost
			i := index(nx, ny, nz)
			if next <= levels[i] {
				continue
			}
			levels[i] = next
			queue = append(queue, lightNode{x: nx, y: ny, z: nz})
		}
	}

	packed := make([]byte, subChunks*2048)
	for y := 0; y < height; y++ {
		for z := 0; z < 16; z++ {
			for x := 0; x < 16; x++ {
				level := levels[index(x, y, z)] & 0x0f
				idx, high := metaOffset(x, y, z)
				if high {
					packed[idx] = (packed[idx] & 0x0f) | (level << 4)
				} else {
					packed[idx] = (packed[idx] & 0xf0) | level
				}
			}
		}
	}
	return packed
}
