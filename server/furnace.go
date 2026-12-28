//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package server

import (
	"ControCarro/item"
	"ControCarro/logger"
	"ControCarro/packet"
	"ControCarro/world"
)

const (
	IDFurnaceBlock    = 61
	IDFurnaceLitBlock = 62
)

func (l *Engine) openFurnace(sess *Session, x, y, z int32) {

	if ox, oy, oz, ok := sess.OpenFurnace(); ok && ox == x && oy == y && oz == z {
		return
	}

	l.closeOldContainerForChest(sess)
	windowID := sess.setOpenFurnace(x, y, z)

	contents := world.FurnaceContents(x, y, z)

	l.sendPackets(
		sess,
		packet.ContainerOpen(windowID, packet.ContainerTypeFurnace, x, y, z),
		packet.ContainerContent(windowID, sess.EntityID, contents[:]),
	)

	l.sendFurnaceProgress(sess, x, y, z)

	logger.Debug("%s opened furnace at %d %d %d", sess.Name(), x, y, z)
}

func (l *Engine) sendFurnaceProgress(sess *Session, x, y, z int32) {
	windowID, ok := sess.ContainerWindowID()
	if !ok {
		return
	}
	s := world.FurnaceStateAt(x, y, z)

	burn := int32(0)
	maxBurn := s.MaxBurn

	if maxBurn > 0 {
		burn = s.BurnTime
	} else {
		maxBurn = 1
	}

	l.sendPackets(
		sess,
		packet.ContainerSetData(windowID, packet.FurnacePropertyCook, s.CookTime),
		packet.ContainerSetData(windowID, packet.FurnacePropertyBurn, burn),
		packet.ContainerSetData(windowID, packet.FurnacePropertyMaxBurn, maxBurn),
	)
}

func (l *Engine) handleFurnaceSlot(sess *Session, slot int32, stack item.Stack) {
	x, y, z, ok := sess.OpenFurnace()
	if !ok {
		return
	}

	if slot < 0 || slot >= world.FurnaceSize {
		return
	}

	if slot == world.FurnaceSlotFuel && !stack.Empty() && !item.IsFuel(stack) {
		l.sendFurnaceContents(sess, x, y, z)
		return
	}

	if !validClientInventoryStack(stack) {
		l.sendFurnaceContents(sess, x, y, z)
		return
	}

	if slot == world.FurnaceSlotOutput {
		before := world.FurnaceContents(x, y, z)[world.FurnaceSlotOutput]
		if !stack.Empty() && (before.Empty() || before.ID != stack.ID || before.Damage != stack.Damage || stack.Count > before.Count) {
			l.sendFurnaceContents(sess, x, y, z)
			return
		}
	}

	if l.applySlotChange(sess, changeTarget{furnace: true, x: x, y: y, z: z, slot: slot}, stack) == transactionRejected {
		l.sendFurnaceContents(sess, x, y, z)
		l.sendInventoryContent(sess)
	}
}

func (l *Engine) sendFurnaceContents(sess *Session, x, y, z int32) {
	windowID, ok := sess.ContainerWindowID()
	if !ok {
		return
	}
	l.sendPackets(sess, packet.ContainerContent(windowID, sess.EntityID, furnaceSlots(x, y, z)))
}

func furnaceSlots(x, y, z int32) []item.Stack {
	contents := world.FurnaceContents(x, y, z)

	return contents[:]
}

func (l *Engine) tickFurnaces() {
	l.containerTxMu.Lock()
	results := world.TickFurnaces()
	l.containerTxMu.Unlock()

	if len(results) == 0 {
		return
	}

	for _, r := range results {
		x, y, z := r.Pos[0], r.Pos[1], r.Pos[2]

		want := int32(IDFurnaceBlock)
		if r.Lit {
			want = IDFurnaceLitBlock
		}

		if current := world.Default.GetBlock(x, y, z); current == IDFurnaceBlock || current == IDFurnaceLitBlock {
			if current != want {
				meta := world.Default.GetMeta(x, y, z)

				world.Default.SetBlock(x, y, z, want, meta)
				l.broadcastInWorld(world.Default, packet.UpdateBlock(x, y, z, want, meta))
			}
		}

		for _, sess := range l.sessions.all() {
			if sess.isClosed() {
				continue
			}

			ox, oy, oz, ok := sess.OpenFurnace()
			if !ok || ox != x || oy != y || oz != z {
				continue
			}

			items := r.Items

			windowID, ok := sess.ContainerWindowID()
			if !ok {
				continue
			}
			l.sendPackets(sess, packet.ContainerContent(windowID, sess.EntityID, items[:]))
			l.sendFurnaceProgress(sess, x, y, z)
		}
	}
}

func (l *Engine) spillFurnace(x, y, z int32) {
	if l.sessions != nil {
		for _, s := range l.sessions.all() {
			if fx, fy, fz, ok := s.OpenFurnace(); ok && fx == x && fy == y && fz == z {
				windowID, _ := s.ContainerWindowID()
				s.clearOpenFurnace()
				l.returnFloating(s)
				if windowID != 0 {
					l.sendPackets(s, packet.ContainerClose(windowID))
				}
			}
		}
	}
	l.containerTxMu.Lock()
	contents := world.TakeFurnace(x, y, z)
	l.containerTxMu.Unlock()
	for _, stack := range contents {
		l.spawnDroppedItem(
			stack,
			float32(x)+0.5,
			float32(y)+0.8,
			float32(z)+0.5,
			0, 0.15, 0,
			PickupDelayBlock,
		)
	}
}
