//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package server

import (
	"math"
	"strings"
	"time"

	"ControCarro/config"
	"ControCarro/packet"
	"ControCarro/world"
)

const (
	portalMinWidth  = 2
	portalMaxWidth  = 21
	portalMinHeight = 3
	portalMaxHeight = 21
)

type portalFrame struct {
	originX, originY, originZ int32
	axisX                     bool
	width, height             int32
}

func isPortalInterior(id int32) bool {
	return id == world.BlockAir || id == world.BlockFire || id == world.BlockPortal
}

func detectPortalFrame(w *world.World, x, y, z int32, axisX bool) (portalFrame, bool) {
	if !isPortalInterior(w.GetBlock(x, y, z)) {
		return portalFrame{}, false
	}
	dx, dz := int32(0), int32(1)
	if axisX {
		dx, dz = 1, 0
	}

	by := y
	for by > 1 && isPortalInterior(w.GetBlock(x, by-1, z)) {
		by--
		if y-by > portalMaxHeight {
			return portalFrame{}, false
		}
	}
	if w.GetBlock(x, by-1, z) != world.BlockObsidian {
		return portalFrame{}, false
	}

	bx, bz := x, z
	for steps := int32(0); steps <= portalMaxWidth; steps++ {
		if !isPortalInterior(w.GetBlock(bx-dx, by, bz-dz)) {
			break
		}
		bx -= dx
		bz -= dz
	}
	if w.GetBlock(bx-dx, by, bz-dz) != world.BlockObsidian {
		return portalFrame{}, false
	}

	width := int32(0)
	for width <= portalMaxWidth {
		cx, cz := bx+dx*width, bz+dz*width
		if !isPortalInterior(w.GetBlock(cx, by, cz)) {
			break
		}
		if w.GetBlock(cx, by-1, cz) != world.BlockObsidian {
			return portalFrame{}, false
		}
		width++
	}
	if width < portalMinWidth || width > portalMaxWidth {
		return portalFrame{}, false
	}
	if w.GetBlock(bx+dx*width, by, bz+dz*width) != world.BlockObsidian {
		return portalFrame{}, false
	}

	height := int32(0)
	for height <= portalMaxHeight {
		cy := by + height
		if w.GetBlock(bx, cy, bz) == world.BlockObsidian {
			break
		}
		if w.GetBlock(bx-dx, cy, bz-dz) != world.BlockObsidian ||
			w.GetBlock(bx+dx*width, cy, bz+dz*width) != world.BlockObsidian {
			return portalFrame{}, false
		}
		for col := int32(0); col < width; col++ {
			if !isPortalInterior(w.GetBlock(bx+dx*col, cy, bz+dz*col)) {
				return portalFrame{}, false
			}
		}
		height++
	}
	if height < portalMinHeight || height > portalMaxHeight {
		return portalFrame{}, false
	}

	topY := by + height
	for col := int32(0); col < width; col++ {
		if w.GetBlock(bx+dx*col, topY, bz+dz*col) != world.BlockObsidian {
			return portalFrame{}, false
		}
	}

	return portalFrame{
		originX: bx,
		originY: by,
		originZ: bz,
		axisX:   axisX,
		width:   width,
		height:  height,
	}, true
}

func (l *Engine) tryActivateNetherPortal(sess *Session, x, y, z int32) bool {
	if !config.Core.World.AllowNether {
		return false
	}
	w := l.worldOf(sess)
	for _, axisX := range []bool{true, false} {
		frame, ok := detectPortalFrame(w, x, y, z, axisX)
		if !ok {
			continue
		}
		dx, dz := int32(0), int32(1)
		meta := int32(2)
		if frame.axisX {
			dx, dz = 1, 0
			meta = 1
		}
		wn := ""
		if sess != nil {
			wn = sess.WorldName()
		}
		for col := int32(0); col < frame.width; col++ {
			for row := int32(0); row < frame.height; row++ {
				px := frame.originX + dx*col
				py := frame.originY + row
				pz := frame.originZ + dz*col
				w.SetBlock(px, py, pz, world.BlockPortal, meta)
				l.broadcastWorld(wn, packet.UpdateBlock(px, py, pz, world.BlockPortal, meta))
			}
		}
		l.broadcastWorldSound(w, packet.SoundIgnite, float32(x)+0.5, float32(y)+0.5, float32(z)+0.5, -1)
		return true
	}
	return false
}

func (l *Engine) breakConnectedPortal(sess *Session, x, y, z int32) {
	w := l.worldOf(sess)
	wn := ""
	if sess != nil {
		wn = sess.WorldName()
	}
	type pos struct{ x, y, z int32 }
	queue := []pos{{x, y, z}}
	visited := map[pos]bool{{x, y, z}: true}
	dirs := [6][3]int32{{1, 0, 0}, {-1, 0, 0}, {0, 1, 0}, {0, -1, 0}, {0, 0, 1}, {0, 0, -1}}

	for len(queue) > 0 && len(visited) < 512 {
		cur := queue[0]
		queue = queue[1:]
		for _, d := range dirs {
			n := pos{cur.x + d[0], cur.y + d[1], cur.z + d[2]}
			if visited[n] || n.y <= 0 || n.y >= world.Height {
				continue
			}
			if w.GetBlock(n.x, n.y, n.z) == world.BlockPortal {
				visited[n] = true
				w.SetBlock(n.x, n.y, n.z, world.BlockAir, 0)
				l.broadcastWorld(wn, packet.UpdateBlock(n.x, n.y, n.z, world.BlockAir, 0))
				queue = append(queue, n)
			}
		}
	}
}

func safePortalExit(w *world.World, x, y, z int32) (float32, float32, float32) {
	offsets := [4][2]int32{{0, 1}, {0, -1}, {1, 0}, {-1, 0}}
	for _, o := range offsets {
		ex, ez := x+o[0], z+o[1]
		if w.GetBlock(ex, y, ez) == world.BlockAir &&
			w.GetBlock(ex, y+1, ez) == world.BlockAir &&
			w.GetBlock(ex, y-1, ez) != world.BlockAir &&
			w.GetBlock(ex, y-1, ez) != world.BlockPortal {
			return float32(ex) + 0.5, float32(y), float32(ez) + 0.5
		}
	}
	ex, ez := x, z+1
	if w.GetBlock(ex, y, ez) == world.BlockPortal || w.GetBlock(ex, y, ez) == world.BlockObsidian {
		ex, ez = x+1, z
	}
	if w.GetBlock(ex, y-1, ez) == world.BlockAir {
		w.SetBlock(ex, y-1, ez, world.BlockObsidian, 0)
	}
	w.SetBlock(ex, y, ez, world.BlockAir, 0)
	w.SetBlock(ex, y+1, ez, world.BlockAir, 0)
	return float32(ex) + 0.5, float32(y), float32(ez) + 0.5
}

func findOrBuildReturnPortal(w *world.World, dim world.DimensionID, tx, tz int32) (float32, float32, float32) {

	for r := int32(0); r <= 24; r += 2 {
		for dx := -r; dx <= r; dx += 2 {
			for dz := -r; dz <= r; dz += 2 {
				x, z := tx+dx, tz+dz
				maxY := int32(120)
				if dim == world.DimensionOverworld {
					maxY = 220
				}
				for y := int32(4); y < maxY; y++ {
					if w.GetBlock(x, y, z) == world.BlockPortal && w.GetBlock(x, y-1, z) == world.BlockObsidian {
						return safePortalExit(w, x, y, z)
					}
				}
			}
		}
	}

	var sx, sy, sz int32
	if dim == world.DimensionNether {
		sx, sy, sz = w.FindSafeNetherSpawn(tx, tz, 16)
	} else {
		sx, sy, sz = w.FindSafeSpawn(tx, tz, 16)
	}

	for dx := int32(-1); dx <= 2; dx++ {
		for dz := int32(-1); dz <= 1; dz++ {
			w.SetBlock(sx+dx, sy-1, sz+dz, world.BlockObsidian, 0)
			for dy := int32(0); dy <= 3; dy++ {
				w.SetBlock(sx+dx, sy+dy, sz+dz, world.BlockAir, 0)
			}
		}
	}

	for col := int32(-1); col <= 2; col++ {
		w.SetBlock(sx+col, sy-1, sz, world.BlockObsidian, 0)
		w.SetBlock(sx+col, sy+3, sz, world.BlockObsidian, 0)
	}
	for row := int32(0); row <= 2; row++ {
		w.SetBlock(sx-1, sy+row, sz, world.BlockObsidian, 0)
		w.SetBlock(sx+2, sy+row, sz, world.BlockObsidian, 0)
		w.SetBlock(sx, sy+row, sz, world.BlockPortal, 1)
		w.SetBlock(sx+1, sy+row, sz, world.BlockPortal, 1)
	}
	return float32(sx) + 0.5, float32(sy), float32(sz) + 1.5
}

func (l *Engine) tickPortals(sessions []*Session, now time.Time) {
	if !config.Core.World.AllowNether {
		return
	}
	for _, s := range sessions {
		if s == nil || s.isClosed() || s.State() != StateSpawned || s.IsDead() {
			continue
		}
		px, py, pz := s.Position()
		bx := int32(math.Floor(float64(px)))
		by := int32(math.Floor(float64(py)))
		bz := int32(math.Floor(float64(pz)))
		w := l.worldOf(s)
		inPortal := w.GetBlock(bx, by, bz) == world.BlockPortal || w.GetBlock(bx, by+1, bz) == world.BlockPortal

		s.mu.Lock()
		if !inPortal {
			s.portalTicks = 0
			s.mu.Unlock()
			continue
		}
		if now.Before(s.portalCooldownUntil) {
			s.mu.Unlock()
			continue
		}
		s.portalTicks++
		ticks := s.portalTicks
		gm := s.gameMode
		s.mu.Unlock()

		if gm != 1 && ticks < 60 {
			continue
		}

		s.mu.Lock()
		s.portalTicks = 0
		s.portalCooldownUntil = now.Add(6 * time.Second)
		s.mu.Unlock()

		primary := worldDirectoryName()
		if strings.EqualFold(s.WorldName(), primary) {
			nether, err := l.ensureNetherWorld()
			if err != nil {
				continue
			}
			rx, ry, rz := findOrBuildReturnPortal(nether.World, world.DimensionNether, bx/8, bz/8)
			_ = l.TransferSessionToWorld(s, nether.Name, rx, ry, rz)
		} else {
			mw, ok := world.Worlds.Get(primary)
			if !ok {
				continue
			}
			rx, ry, rz := findOrBuildReturnPortal(mw.World, world.DimensionOverworld, bx*8, bz*8)
			_ = l.TransferSessionToWorld(s, mw.Name, rx, ry, rz)
		}
	}
}
