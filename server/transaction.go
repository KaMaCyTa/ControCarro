//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package server

import (
	"time"

	"ControCarro/item"
	"ControCarro/logger"
	"ControCarro/packet"
	"ControCarro/world"
)

const (
	inventoryTransactionTimeout = 500 * time.Millisecond
	ledgerIdleReturnTimeout     = 30 * time.Second
	maxPendingTransactions      = 128
)

type changeTarget struct {
	armor   bool
	offhand bool
	chest   bool
	furnace bool
	extra   bool
	blockID int32
	x, y, z int32
	slot    int32
}

type transactionKind uint8

const (
	transactionSlot transactionKind = iota
	transactionDrop
	transactionCraft
)

type transactionState uint8

const (
	transactionPending transactionState = iota
	transactionApplied
	transactionRejected
)

type inventoryTransaction struct {
	kind    transactionKind
	state   transactionState
	created time.Time

	target changeTarget
	before item.Stack
	after  item.Stack
	epoch  uint64

	drop item.Stack

	craftInput  []item.Stack
	craftOutput item.Stack
}

func sameStack(a, b item.Stack) bool {
	if a.Empty() && b.Empty() {
		return true
	}
	return a.ID == b.ID && a.Damage == b.Damage && a.Count == b.Count && a.Tag == b.Tag
}

func isSharedContainerTarget(target changeTarget) bool {
	if target.chest || target.furnace {
		return true
	}
	return target.extra && target.blockID != world.BlockEnderChest && target.blockID != world.BlockAnvil && target.blockID != blockEnchantingTable
}

func sameContainer(a, b changeTarget) bool {
	if a.chest && b.chest {
		ax, ay, az := world.ChestPrimary(a.x, a.y, a.z)
		bx, by, bz := world.ChestPrimary(b.x, b.y, b.z)
		return ax == bx && ay == by && az == bz
	}
	if a.furnace && b.furnace {
		return a.x == b.x && a.y == b.y && a.z == b.z
	}
	if a.extra && b.extra {
		return a.blockID == b.blockID && a.x == b.x && a.y == b.y && a.z == b.z
	}
	return false
}

func (l *Engine) applySlotChange(sess *Session, target changeTarget, after item.Stack) transactionState {
	if sess.GameMode() == 1 {
		if isSharedContainerTarget(target) {
			l.containerTxMu.Lock()
			l.writeSlot(sess, target, after)
			l.containerTxMu.Unlock()
		} else {
			l.writeSlot(sess, target, after)
		}
		l.notifyTransactionApplied(sess, target)
		return transactionApplied
	}

	sess.txMu.Lock()
	defer sess.txMu.Unlock()

	if len(sess.pendingTx) >= maxPendingTransactions {
		logger.Warn("%s sent too many pending inventory transactions", sess.Name())
		l.resyncChangeTarget(sess, target)
		return transactionRejected
	}

	var before item.Stack
	foundPending := false
	for i := len(sess.pendingTx) - 1; i >= 0; i-- {
		prev := sess.pendingTx[i]
		if prev != nil && prev.state == transactionPending && prev.kind == transactionSlot && prev.target == target {
			before = prev.after
			foundPending = true
			break
		}
	}
	if !foundPending {
		if isSharedContainerTarget(target) {
			l.containerTxMu.Lock()
			before = l.readSlot(sess, target)
			l.containerTxMu.Unlock()
		} else {
			before = l.readSlot(sess, target)
		}
	}
	if sameStack(before, after) {
		if isSharedContainerTarget(target) && before.Empty() && after.Empty() {
			l.resyncChangeTarget(sess, target)
		}
		return transactionApplied
	}

	tx := &inventoryTransaction{
		kind:    transactionSlot,
		state:   transactionPending,
		created: time.Now(),
		target:  target,
		before:  before,
		after:   after,
	}
	if target.chest || target.furnace || target.extra {
		tx.epoch = sess.containerEpochNow()
	}

	sess.pendingTx = append(sess.pendingTx, tx)
	l.processInventoryTransactionsLocked(sess, time.Now())
	return tx.state
}

func (l *Engine) queueDropTransaction(sess *Session, stack item.Stack) transactionState {
	if sess.GameMode() == 1 {
		x, y, z := sess.Position()
		l.throwItem(sess, stack, x, y, z)
		return transactionApplied
	}

	tx := &inventoryTransaction{
		kind:    transactionDrop,
		state:   transactionPending,
		created: time.Now(),
		drop:    stack,
	}
	if !l.enqueueInventoryTransaction(sess, tx) {
		l.sendInventoryContentSafe(sess)
		return transactionRejected
	}
	return tx.state
}

func (l *Engine) queueCraftTransaction(sess *Session, consumed []item.Stack, result item.Stack) transactionState {
	if sess.GameMode() == 1 {
		return transactionApplied
	}

	inputs := append([]item.Stack(nil), consumed...)
	tx := &inventoryTransaction{
		kind:        transactionCraft,
		state:       transactionPending,
		created:     time.Now(),
		craftInput:  inputs,
		craftOutput: result,
	}
	if !l.enqueueInventoryTransaction(sess, tx) {
		l.sendInventoryContentSafe(sess)
		return transactionRejected
	}
	return tx.state
}

func (l *Engine) enqueueInventoryTransaction(sess *Session, tx *inventoryTransaction) bool {
	sess.txMu.Lock()
	defer sess.txMu.Unlock()

	if len(sess.pendingTx) >= maxPendingTransactions {
		tx.state = transactionRejected
		logger.Warn("%s sent too many pending inventory transactions", sess.Name())
		return false
	}

	sess.pendingTx = append(sess.pendingTx, tx)
	l.processInventoryTransactionsLocked(sess, time.Now())
	return true
}

func (l *Engine) processInventoryTransactions(sess *Session, now time.Time) {
	sess.txMu.Lock()
	l.processInventoryTransactionsLocked(sess, now)
	sess.txMu.Unlock()
}

func (l *Engine) processInventoryTransactionsLocked(sess *Session, now time.Time) {
	var rejectedContainers []changeTarget
	for pass := 0; len(sess.pendingTx) > 0 && pass <= len(sess.pendingTx); pass++ {
		madeProgress := false
		remaining := sess.pendingTx[:0]
		var blockedSlots map[changeTarget]bool

		for _, tx := range sess.pendingTx {
			if tx == nil || tx.state != transactionPending {
				continue
			}

			if now.Sub(tx.created) >= inventoryTransactionTimeout {
				tx.state = transactionRejected
				if tx.kind == transactionSlot && (tx.target.chest || tx.target.furnace || tx.target.extra) {
					rejectedContainers = append(rejectedContainers, tx.target)
				}
				l.rejectInventoryTransaction(sess, tx, "timed out waiting for a valid source")
				madeProgress = true
				continue
			}

			if tx.kind == transactionSlot && blockedSlots != nil && blockedSlots[tx.target] {
				remaining = append(remaining, tx)
				continue
			}

			state := l.tryInventoryTransaction(sess, tx)
			tx.state = state
			switch state {
			case transactionApplied:
				madeProgress = true
			case transactionRejected:
				madeProgress = true
				if tx.kind == transactionSlot && (tx.target.chest || tx.target.furnace || tx.target.extra) {
					rejectedContainers = append(rejectedContainers, tx.target)
				}
				l.rejectInventoryTransaction(sess, tx, "stale or invalid transaction")
			default:
				if tx.kind == transactionSlot {
					if blockedSlots == nil {
						blockedSlots = make(map[changeTarget]bool)
					}
					blockedSlots[tx.target] = true
				}
				remaining = append(remaining, tx)
			}
		}

		sess.pendingTx = remaining
		if !madeProgress || len(sess.pendingTx) == 0 {
			break
		}
	}

	if len(rejectedContainers) > 0 {
		remaining := sess.pendingTx[:0]
		for _, tx := range sess.pendingTx {
			if tx == nil || tx.state != transactionPending {
				continue
			}
			dropTx := false
			if tx.kind == transactionSlot {
				for _, rc := range rejectedContainers {
					if sameContainer(tx.target, rc) {
						dropTx = true
						break
					}
				}
			}
			if dropTx {
				tx.state = transactionRejected
				continue
			}
			remaining = append(remaining, tx)
		}
		sess.pendingTx = remaining

		if len(sess.pendingTx) == 0 && sess.ledgerStore().HasItems() {
			stacks := sess.ledgerStore().DrainStacks()
			sess.ledgerLastPut = time.Time{}
			l.returnStacksToSession(sess, stacks)
		}
		for _, rc := range rejectedContainers {
			l.resyncChangeTarget(sess, rc)
		}
		l.sendInventoryContentSafe(sess)
	}

	if len(sess.pendingTx) == 0 && sess.ledgerStore().HasItems() &&
		!sess.hasAnyOpenContainer() &&
		!sess.ledgerLastPut.IsZero() && now.Sub(sess.ledgerLastPut) >= ledgerIdleReturnTimeout {
		stacks := sess.ledgerStore().DrainStacks()
		sess.ledgerLastPut = time.Time{}
		l.returnStacksToSession(sess, stacks)
		if len(stacks) > 0 {
			l.sendInventoryContentSafe(sess)
		}
	}
}

func (s *Session) hasAnyOpenContainer() bool {
	if _, _, _, open := s.OpenChest(); open {
		return true
	}
	if _, _, _, open := s.OpenFurnace(); open {
		return true
	}
	if _, _, _, _, open := s.OpenExtra(); open {
		return true
	}
	return false
}

func (l *Engine) tryInventoryTransaction(sess *Session, tx *inventoryTransaction) transactionState {
	switch tx.kind {
	case transactionSlot:
		if (tx.target.chest || tx.target.furnace || tx.target.extra) && tx.epoch != sess.containerEpochNow() {
			return transactionRejected
		}
		shared := isSharedContainerTarget(tx.target)
		if shared {
			l.containerTxMu.Lock()
		}
		if tx.target.chest && !isChestID(world.Default.GetBlock(tx.target.x, tx.target.y, tx.target.z)) {
			if shared {
				l.containerTxMu.Unlock()
			}
			return transactionRejected
		}
		if tx.target.furnace {
			blockID := world.Default.GetBlock(tx.target.x, tx.target.y, tx.target.z)
			if blockID != IDFurnaceBlock && blockID != IDFurnaceLitBlock {
				if shared {
					l.containerTxMu.Unlock()
				}
				return transactionRejected
			}
		}
		if tx.target.extra && world.Default.GetBlock(tx.target.x, tx.target.y, tx.target.z) != tx.target.blockID {
			if shared {
				l.containerTxMu.Unlock()
			}
			return transactionRejected
		}
		current := l.readSlot(sess, tx.target)
		if sameStack(tx.before, tx.after) && sameStack(current, tx.after) {
			if shared {
				l.containerTxMu.Unlock()
			}
			return transactionApplied
		}
		if !sameStack(current, tx.before) {
			if !current.Empty() && !tx.before.Empty() &&
				current.ID == tx.before.ID && current.Tag == tx.before.Tag && current.Count == tx.before.Count &&
				(tx.target.armor || item.ArmorDurability(current.ID) > 0 || item.MaxDurability(current.ID) > 0) {
				tx.before = current
			} else {
				if shared {
					l.containerTxMu.Unlock()
				}
				return transactionRejected
			}
		}
		resolved, ok := sess.ledgerStore().ApplyShiftDamageable(tx.before, tx.after)
		if !ok && !tx.target.chest && !tx.target.furnace && !tx.target.extra && !tx.target.armor && !tx.target.offhand {
			if l.tryAuthorizeEnchantingSlot(sess, tx.after) || l.tryAuthorizeAnvilSlot(sess, tx.after) {
				resolved, ok = sess.ledgerStore().ApplyShiftDamageable(tx.before, tx.after)
			}
		}
		if !ok {
			if shared {
				l.containerTxMu.Unlock()
			}
			return transactionPending
		}
		if !tx.before.Empty() && (tx.after.Empty() || tx.after.Count < tx.before.Count) {
			sess.ledgerLastPut = time.Now()
		}
		l.writeSlot(sess, tx.target, resolved)
		if shared {
			l.containerTxMu.Unlock()
		}
		l.notifyTransactionApplied(sess, tx.target)
		if resolved.Damage != tx.after.Damage && sess.Conn != nil {
			if tx.target.armor {
				l.sendArmorContent(sess)
			} else if tx.target.offhand {
				l.sendOffhandContent(sess)
			} else if !tx.target.chest && !tx.target.furnace && !tx.target.extra {
				l.sendInventorySlot(sess, tx.target.slot, resolved)
			}
		}
		return transactionApplied

	case transactionDrop:
		dropStack, ok := sess.ledgerStore().ApplyShiftDamageable(item.Stack{}, tx.drop)
		if !ok {
			return transactionPending
		}
		x, y, z := sess.Position()
		l.throwItem(sess, dropStack, x, y, z)
		return transactionApplied

	case transactionCraft:
		if !sess.ledgerStore().Craft(tx.craftInput, tx.craftOutput) {
			return transactionPending
		}
		return transactionApplied
	}
	return transactionRejected
}

func (l *Engine) rejectInventoryTransaction(sess *Session, tx *inventoryTransaction, reason string) {
	switch tx.kind {
	case transactionSlot:
		logger.Debug("%s rejected inventory slot transaction: %s", sess.Name(), reason)
		l.resyncChangeTarget(sess, tx.target)
	case transactionDrop:
		logger.Debug("%s tried to drop %dx%d without a floating source: %s", sess.Name(), tx.drop.Count, tx.drop.ID, reason)
		l.sendInventoryContentSafe(sess)
	case transactionCraft:
		logger.Debug("%s rejected crafting transaction: %s", sess.Name(), reason)
		l.sendInventoryContentSafe(sess)
	}
}

func (l *Engine) settleFloating(sess *Session, now time.Time) {
	l.processInventoryTransactions(sess, now)
}

func (s *Session) shiftFloating(before, after item.Stack) bool {
	return s.ledgerStore().ApplyShift(before, after)
}

func (s *Session) noteProduced(stack item.Stack) { s.ledgerStore().Produce(stack) }
func (s *Session) noteConsumed(stack item.Stack) bool {
	return s.ledgerStore().Consume(stack)
}
func (s *Session) noteConsumedAnyDamage(id, count int32) bool {
	return s.ledgerStore().ConsumeAnyDamage(id, count)
}

func (l *Engine) drainFloating(sess *Session) []item.Stack {
	sess.txMu.Lock()
	for _, tx := range sess.pendingTx {
		if tx != nil && tx.state == transactionPending {
			tx.state = transactionRejected
		}
	}
	sess.pendingTx = nil
	stacks := sess.ledgerStore().DrainStacks()
	sess.txMu.Unlock()
	return stacks
}

func (l *Engine) returnStacksToSession(sess *Session, stacks []item.Stack) {
	if sess == nil || len(stacks) == 0 {
		return
	}
	inv := sess.inventoryStore()
	x, y, z := sess.Position()
	wn := sess.WorldName()
	for _, stack := range stacks {
		if stack.Empty() {
			continue
		}
		left := inv.Add(stack)
		if left > 0 {
			drop := stack
			drop.Count = left
			l.spawnDroppedItemInWorld(wn, drop, x, y+0.6, z, 0, 0.15, 0, PickupDelayBlock)
		}
	}
	sess.reconcileHotbarLinks()
}

func (l *Engine) returnFloating(sess *Session) {
	l.settleEnchantingLapis(sess)
	stacks := l.drainFloating(sess)
	if len(stacks) == 0 {
		return
	}
	l.returnStacksToSession(sess, stacks)
	l.sendInventoryContentSafe(sess)
}

func (l *Engine) returnFloatingAfterClose(sess *Session) {
	epoch := sess.containerEpochNow()
	go func() {
		time.Sleep(400 * time.Millisecond)
		if sess.isClosed() || !sess.containerStillClosed(epoch) {
			return
		}
		l.processInventoryTransactions(sess, time.Now())
		l.settleEnchantingLapis(sess)
		l.returnFloating(sess)
		l.sendInventoryContentSafe(sess)
	}()
}

func (l *Engine) readSlot(sess *Session, target changeTarget) item.Stack {
	if target.offhand {
		return sess.OffhandItem()
	}
	if target.armor {
		return sess.inventoryStore().ArmorSlot(target.slot)
	}
	if target.extra {
		if target.blockID == world.BlockEnderChest {
			return sess.EnderSlot(target.slot)
		}
		if target.blockID == world.BlockAnvil {
			return sess.anvilSlot(target.slot)
		}
		if target.blockID == blockEnchantingTable {
			return sess.enchantSlot(target.slot)
		}
		contents := world.ContainerContents(target.x, target.y, target.z, target.blockID)
		if target.slot < 0 || int(target.slot) >= len(contents) {
			return item.Stack{}
		}
		return contents[target.slot]
	}
	if target.furnace {
		contents := world.FurnaceContents(target.x, target.y, target.z)
		if target.slot < 0 || int(target.slot) >= len(contents) {
			return item.Stack{}
		}
		return contents[target.slot]
	}
	if target.chest {
		contents := world.ChestContents(target.x, target.y, target.z)
		if target.slot < 0 || int(target.slot) >= len(contents) {
			return item.Stack{}
		}
		return contents[target.slot]
	}
	return sess.inventorySlot(target.slot)
}

func (l *Engine) writeSlot(sess *Session, target changeTarget, after item.Stack) {
	if target.offhand {
		sess.setOffhandItem(after)
		return
	}
	if target.armor {
		sess.inventoryStore().SetArmor(target.slot, after)
		return
	}
	if target.extra {
		switch target.blockID {
		case world.BlockEnderChest:
			sess.setEnderSlot(target.slot, after)
		case world.BlockAnvil:
			sess.setAnvilSlot(target.slot, after)
		case blockEnchantingTable:
			sess.setEnchantSlot(target.slot, after)
		default:
			world.SetContainerSlot(target.x, target.y, target.z, target.blockID, target.slot, after)
		}
		return
	}
	if target.furnace {
		world.SetFurnaceSlot(target.x, target.y, target.z, target.slot, after)
		return
	}
	if target.chest {
		world.SetChestSlot(target.x, target.y, target.z, target.slot, after)
		return
	}
	sess.setInventorySlot(target.slot, after)
}

func (l *Engine) notifyTransactionApplied(sess *Session, target changeTarget) {
	if target.offhand {
		if sess.Conn != nil {
			l.sendOffhandContent(sess)
		}
		return
	}
	if target.armor {

		if sess.Conn != nil {
			l.broadcastExcept(sess, packet.MobArmorEquipment(sess.EntityID, sess.ArmorSnapshot()))
		}
		return
	}
	if target.extra {
		if l.sessions != nil && target.blockID != world.BlockEnderChest && target.blockID != world.BlockAnvil && target.blockID != blockEnchantingTable {
			for _, viewer := range l.sessions.all() {
				if viewer == sess || viewer.Conn == nil || viewer.isClosed() {
					continue
				}
				x, y, z, id, ok := viewer.OpenExtra()
				if ok && x == target.x && y == target.y && z == target.z && id == target.blockID {
					l.sendExtraContents(viewer, x, y, z, id)
				}
			}
		}
		return
	}
	if target.furnace {
		if l.sessions == nil {
			return
		}
		for _, viewer := range l.sessions.all() {
			if viewer == sess || viewer.Conn == nil || viewer.isClosed() {
				continue
			}
			x, y, z, ok := viewer.OpenFurnace()
			if ok && x == target.x && y == target.y && z == target.z {
				l.sendFurnaceContents(viewer, target.x, target.y, target.z)
			}
		}
		return
	}
	if target.chest {
		if l.sessions == nil {
			return
		}
		px, py, pz := world.ChestPrimary(target.x, target.y, target.z)
		for _, viewer := range l.sessions.all() {
			if viewer == sess || viewer.Conn == nil || viewer.isClosed() {
				continue
			}
			x, y, z, ok := viewer.OpenChest()
			if ok && x == px && y == py && z == pz {
				l.sendChestContents(viewer, px, py, pz)
			}
		}
	}
}

func (l *Engine) resyncChangeTarget(sess *Session, target changeTarget) {
	if sess.Conn == nil {
		return
	}
	if target.offhand {
		l.sendOffhandContent(sess)
		return
	}
	if target.armor {
		l.sendArmorContent(sess)
		return
	}
	if target.extra {
		l.sendExtraContents(sess, target.x, target.y, target.z, target.blockID)
		return
	}
	if target.furnace {
		l.sendFurnaceContents(sess, target.x, target.y, target.z)
		return
	}
	if target.chest {
		if x, y, z, ok := sess.OpenChest(); ok {
			l.sendChestContents(sess, x, y, z)
		}
		return
	}
	l.sendInventoryContent(sess)
}

func (l *Engine) sendInventoryContentSafe(sess *Session) {
	if sess.Conn != nil {
		l.sendInventoryContent(sess)
	}
}
