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
	"ControCarro/protocol"
)

type craftingEvent struct {
	windowID    byte
	craftType   int32
	recipeIndex int32
	input       []item.Stack
	output      []item.Stack
}

func decodeCraftingEvent(packetData []byte) (craftingEvent, bool) {
	var ev craftingEvent
	if len(packetData) < 2 {
		return ev, false
	}

	stream := protocol.NewReader(packetData[1:])

	ev.windowID = stream.Byte()
	ev.craftType = stream.SignedVarInt()
	ev.recipeIndex = stream.LInt()
	stream.Skip(12)
	if stream.Err() != nil {
		return ev, false
	}
	input, ok := readCraftingSlots(stream)
	if !ok {
		return ev, false
	}
	output, ok := readCraftingSlots(stream)
	if !ok {
		return ev, false
	}

	ev.input = input
	ev.output = output
	return ev, true
}

func readCraftingSlots(stream *protocol.Reader) ([]item.Stack, bool) {
	count := stream.VarInt()
	if stream.Err() != nil {
		return nil, false
	}
	if count > 128 {
		return nil, false
	}

	slots := make([]item.Stack, 0, count)
	for i := uint32(0); i < count; i++ {
		stack := readSlot(stream)
		if stream.Err() != nil {
			return nil, false
		}
		slots = append(slots, stack)
	}

	return slots, true
}

func sameRecipeResult(want, got item.Stack) bool {
	if want.Empty() || got.Empty() {
		return want.Empty() && got.Empty()
	}
	if want.ID != got.ID || want.Count != got.Count {
		return false
	}
	return want.Damage < 0 || want.Damage == got.Damage
}

func matchRecipeInput(recipe item.Recipe, input []item.Stack) ([]item.Stack, bool) {
	if len(input) == 0 {
		return nil, true
	}

	type need struct {
		stack item.Stack
		left  int32
	}

	needs := make([]need, 0, len(recipe.Ingredients))
	for _, ing := range recipe.Ingredients {
		if ing.Empty() {
			continue
		}
		count := ing.Count

		if recipe.Shaped() || count <= 0 {
			count = 1
		}
		needs = append(needs, need{stack: ing, left: count})
	}

	var consumed []item.Stack
	for _, got := range input {
		if got.Empty() {
			continue
		}

		left := got.Count
		if recipe.Shaped() || left <= 0 {
			left = 1
		}

		for i := range needs {
			if left == 0 {
				break
			}
			if needs[i].left <= 0 || needs[i].stack.ID != got.ID {
				continue
			}
			if needs[i].stack.Damage >= 0 && needs[i].stack.Damage != got.Damage {
				continue
			}

			use := left
			if use > needs[i].left {
				use = needs[i].left
			}
			needs[i].left -= use
			left -= use
			consumed = append(consumed, item.Stack{ID: got.ID, Damage: got.Damage, Count: use})
		}

		if left > 0 {
			return nil, false
		}
	}

	for _, n := range needs {
		if n.left > 0 {
			return nil, false
		}
	}

	return consumed, true
}

func resolveCraftingRecipe(ev craftingEvent) (item.Recipe, int32, []item.Stack, bool) {
	if len(ev.output) == 0 || ev.output[0].Empty() {
		return item.Recipe{}, -1, nil, false
	}

	if recipe, ok := item.RecipeByIndex(ev.recipeIndex); ok && sameRecipeResult(recipe.Result, ev.output[0]) {
		if consumed, ok := matchRecipeInput(recipe, ev.input); ok {
			return recipe, ev.recipeIndex, consumed, true
		}
	}

	for i, recipe := range item.Recipes() {
		if !sameRecipeResult(recipe.Result, ev.output[0]) {
			continue
		}
		if consumed, ok := matchRecipeInput(recipe, ev.input); ok {
			return recipe, int32(i), consumed, true
		}
	}

	return item.Recipe{}, -1, nil, false
}

func (l *Engine) handleCraftingEvent(sess *Session, packetData []byte) {
	if sess.IsDead() {
		return
	}
	sess.suppressSwingSound(350 * time.Millisecond)

	ev, ok := decodeCraftingEvent(packetData)
	if !ok {
		logger.Debug("%s sent malformed crafting event", sess.Name())
		l.sendInventoryContent(sess)
		return
	}

	if l.handleAnvilCraft(sess, ev) {
		return
	}

	recipe, resolvedIndex, consumed, ok := resolveCraftingRecipe(ev)
	if !ok {
		logger.Debug("%s sent unmatched craft uuid=%d", sess.Name(), ev.recipeIndex)
		l.sendInventoryContent(sess)
		return
	}

	if resolvedIndex != ev.recipeIndex {
		logger.Debug("%s craft uuid corrected %d -> %d for result id=%d", sess.Name(), ev.recipeIndex, resolvedIndex, recipe.Result.ID)
	}

	craftInputs := consumed
	if len(craftInputs) == 0 {
		craftInputs = make([]item.Stack, 0, len(recipe.Ingredients))
		for _, ing := range recipe.Ingredients {
			if ing.Empty() {
				continue
			}
			consume := ing
			if recipe.Shaped() || consume.Count <= 0 {
				consume.Count = 1
			}
			craftInputs = append(craftInputs, consume)
		}
	}

	state := l.queueCraftTransaction(sess, craftInputs, ev.output[0])
	if state == transactionRejected {
		l.sendInventoryContentSafe(sess)
		return
	}
	if state == transactionApplied {
		logger.Debug("%s crafted id=%d count=%d", sess.Name(), recipe.Result.ID, recipe.Result.Count)
	}
}
