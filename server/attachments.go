//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package server

import (
	"ControCarro/block"
	"ControCarro/packet"
	"ControCarro/world"
)

func supportPosition(x, y, z, id, meta int32) (int32, int32, int32, bool) {

	byFace := func(face int32) (int32, int32, int32, bool) {
		if face < 0 || face > 5 {
			return 0, 0, 0, false
		}
		dx, dy, dz := faceOffset(face)
		return x - dx, y - dy, z - dz, true
	}

	switch id {
	case world.BlockTallGrass, world.BlockDeadBush, world.BlockDandelion, world.BlockRedFlower, world.BlockBrownMushroom, world.BlockRedMushroom, world.BlockDoublePlant:
		return x, y - 1, z, true
	case 6, 55, 78, 83, 93, 94, 140, 171:
		return x, y - 1, z, true
	case block.SignPost:
		return x, y - 1, z, true
	case block.Ladder, block.WallSign:
		return byFace(meta & 0x07)
	case block.Torch, 75, 76:

		faceByMeta := map[int32]int32{0: 1, 1: 5, 2: 4, 3: 3, 4: 2, 5: 1}
		face, ok := faceByMeta[meta&0x07]
		if !ok {
			return 0, 0, 0, false
		}
		return byFace(face)
	case block.StoneButton, block.WoodenButton:
		return byFace(meta & 0x07)
	case block.Lever:

		base := meta & 0x07
		faceByMeta := map[int32]int32{
			0: 0, 7: 0,
			5: 1, 6: 1,
			4: 2, 3: 3, 2: 4, 1: 5,
		}
		face, ok := faceByMeta[base]
		if !ok {
			return 0, 0, 0, false
		}
		return byFace(face)
	case block.StonePressurePlate, block.WoodPressurePlate, block.LightPressurePlate, block.HeavyPressurePlate:
		return x, y - 1, z, true
	}

	return 0, 0, 0, false
}

func isGroundPlant(id int32) bool {
	switch id {
	case world.BlockTallGrass, world.BlockDeadBush, world.BlockDandelion, world.BlockRedFlower,
		world.BlockBrownMushroom, world.BlockRedMushroom, world.BlockDoublePlant,
		6, 55, 75, 76, 78, 83, 93, 94, 140, 171:
		return true
	default:
		return false
	}
}

func attachmentSupported(x, y, z, id, meta int32) bool {
	return attachmentSupportedInWorld(world.Default, x, y, z, id, meta)
}

func attachmentSupportedInWorld(w *world.World, x, y, z, id, meta int32) bool {
	if w == nil {
		w = world.Default
	}
	sx, sy, sz, ok := supportPosition(x, y, z, id, meta)
	if !ok || sy < 0 || sy >= world.Height {
		return false
	}
	below := w.GetBlock(sx, sy, sz)
	switch id {
	case world.BlockTallGrass, world.BlockDandelion, world.BlockRedFlower:
		return below == world.BlockGrass || below == world.BlockDirt || below == world.BlockMycelium
	case 6:
		return below == world.BlockGrass || below == world.BlockDirt || below == 243
	case 83:
		return below == world.BlockGrass || below == world.BlockDirt || below == world.BlockSand || below == 83
	case 171:
		return below != block.Air
	case world.BlockDeadBush:
		return below == world.BlockSand || below == world.BlockDirt || below == world.BlockHardenedClay || below == world.BlockStainedClay
	case world.BlockBrownMushroom, world.BlockRedMushroom:
		return block.SolidSupport(below)
	case world.BlockDoublePlant:
		if meta&8 != 0 {
			return below == world.BlockDoublePlant
		}
		return below == world.BlockGrass || below == world.BlockDirt || below == world.BlockMycelium
	}
	return block.SolidSupport(below)
}

func (l *Engine) settleAttachmentsAround(x, y, z int32) {
	l.settleAttachmentsAroundInWorld(world.Default, x, y, z)
}

func (l *Engine) settleAttachmentsAroundInWorld(w *world.World, x, y, z int32) {
	if w == nil {
		w = world.Default
	}
	type pos struct{ x, y, z int32 }
	queue := []pos{{x, y, z}, {x + 1, y, z}, {x - 1, y, z}, {x, y + 1, z}, {x, y - 1, z}, {x, y, z + 1}, {x, y, z - 1}}
	seen := make(map[pos]struct{}, 32)

	for len(queue) > 0 && len(seen) < 96 {
		p := queue[0]
		queue = queue[1:]
		if p.y < 0 || p.y >= world.Height {
			continue
		}
		if _, ok := seen[p]; ok {
			continue
		}
		seen[p] = struct{}{}

		id := w.GetBlock(p.x, p.y, p.z)
		meta := w.GetMeta(p.x, p.y, p.z)

		if block.IsDoor(id) {
			bottomY := p.y
			if meta&0x08 != 0 {
				bottomY--
			}
			if bottomY < 0 || w.GetBlock(p.x, bottomY, p.z) != id {
				continue
			}
			bottomMeta := w.GetMeta(p.x, bottomY, p.z)
			topOK := bottomY+1 < world.Height && w.GetBlock(p.x, bottomY+1, p.z) == id && w.GetMeta(p.x, bottomY+1, p.z)&0x08 != 0
			belowOK := bottomY > 0 && block.SolidSupport(w.GetBlock(p.x, bottomY-1, p.z))
			if topOK && belowOK && bottomMeta&0x08 == 0 {
				continue
			}

			w.SetBlock(p.x, bottomY, p.z, block.Air, 0)
			if bottomY+1 < world.Height && w.GetBlock(p.x, bottomY+1, p.z) == id {
				w.SetBlock(p.x, bottomY+1, p.z, block.Air, 0)
			}
			l.broadcastInWorld(w,
				packet.UpdateBlock(p.x, bottomY, p.z, block.Air, 0),
				packet.UpdateBlock(p.x, bottomY+1, p.z, block.Air, 0),
			)
			l.spawnBlockDropInWorld(w, nil, id, bottomMeta, p.x, bottomY, p.z)
			queue = append(queue, pos{p.x, bottomY + 1, p.z}, pos{p.x, bottomY + 2, p.z})
			continue
		}

		if !(block.IsAttachment(id) || isGroundPlant(id)) || attachmentSupportedInWorld(w, p.x, p.y, p.z, id, meta) {
			continue
		}

		w.SetBlock(p.x, p.y, p.z, block.Air, 0)

		if isGroundPlant(id) && (id != world.BlockDoublePlant || meta&8 == 0) {
			l.broadcastWorldLevelEvent(w, packet.LevelEventParticleDestroy, float32(p.x), float32(p.y), float32(p.z), id|((meta&15)<<8))
		}
		if id == block.SignPost || id == block.WallSign {
			world.ClearSignText(p.x, p.y, p.z)
		}
		l.broadcastInWorld(w, packet.UpdateBlock(p.x, p.y, p.z, block.Air, 0))
		if id != world.BlockDoublePlant || meta&8 == 0 {
			l.spawnBlockDropInWorld(w, nil, id, meta, p.x, p.y, p.z)
		}
		queue = append(queue,
			pos{p.x + 1, p.y, p.z}, pos{p.x - 1, p.y, p.z},
			pos{p.x, p.y + 1, p.z}, pos{p.x, p.y - 1, p.z},
			pos{p.x, p.y, p.z + 1}, pos{p.x, p.y, p.z - 1},
		)
	}
}
