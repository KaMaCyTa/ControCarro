//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package network

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"os"
	"sync"

	"ControCarro/logger"
	"ControCarro/protocol"
	"ControCarro/resources"
)

type CreativeItem struct {
	ID     int32  `json:"id"`
	Damage int32  `json:"damage"`
	Count  int32  `json:"count"`
	NBTHex string `json:"nbt_hex"`
}

var (
	creativeOnce  sync.Once
	creativeSlots []byte
)

func loadCreativeItems() []CreativeItem {
	data, err := os.ReadFile("resources/creative_items.json")
	if err != nil {
		data = resources.CreativeItemsJSON
	}
	if len(data) == 0 {
		return nil
	}

	var items []CreativeItem

	if err := json.Unmarshal(data, &items); err != nil {
		logger.Error("Failed to parse creative_items.json: %v", err)
		return nil
	}

	logger.Debug("Creative items loaded: %d", len(items))

	return items
}

func writeCreativeSlot(b *bytes.Buffer, ci CreativeItem) {
	if ci.ID <= 0 || ci.Count <= 0 {
		protocol.WriteSignedVarInt(b, 0)
		return
	}

	protocol.WriteSignedVarInt(b, ci.ID)

	auxValue := ((ci.Damage & 0x7fff) << 8) | (ci.Count & 0xff)
	protocol.WriteSignedVarInt(b, auxValue)

	var nbt []byte

	if ci.NBTHex != "" {
		decoded, err := hex.DecodeString(ci.NBTHex)
		if err == nil {
			nbt = decoded
		}
	}

	protocol.WriteLShort(b, uint16(len(nbt)))
	b.Write(nbt)

	protocol.WriteSignedVarInt(b, 0)
	protocol.WriteSignedVarInt(b, 0)
}

func buildCreativeSlots() []byte {
	items := loadCreativeItems()

	b := new(bytes.Buffer)

	protocol.WriteVarInt(b, uint32(len(items)))

	for _, ci := range items {
		writeCreativeSlot(b, ci)
	}

	protocol.WriteVarInt(b, 0)

	return b.Bytes()
}

func CreativeInventoryPacket(entityID int64) []byte {
	creativeOnce.Do(func() {
		creativeSlots = buildCreativeSlots()
	})

	if creativeSlots == nil {
		return nil
	}

	b := new(bytes.Buffer)

	b.WriteByte(0x34)

	protocol.WriteVarInt(b, 0x79)
	protocol.WriteSignedVarInt(b, int32(entityID))

	b.Write(creativeSlots)

	return b.Bytes()
}
