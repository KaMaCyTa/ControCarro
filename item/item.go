//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package item

import (
	"bytes"

	"ControCarro/protocol"
)

const MaxStack = 64

const IDBed = 355

type Stack struct {
	ID     int32
	Damage int32
	Count  int32
	Tag    string
}

func (s Stack) Empty() bool {
	return s.ID <= 0 || s.Count <= 0
}

func EncodeDisplayTag(name string, lore []string) string {
	if name == "" && len(lore) == 0 {
		return ""
	}
	b := new(bytes.Buffer)
	b.WriteByte(10)
	protocol.WriteLShort(b, 0)

	b.WriteByte(10)
	protocol.WriteLShort(b, uint16(len("display")))
	b.WriteString("display")

	if name != "" {
		b.WriteByte(8)
		protocol.WriteLShort(b, uint16(len("Name")))
		b.WriteString("Name")
		protocol.WriteLShort(b, uint16(len(name)))
		b.WriteString(name)
	}
	if len(lore) > 0 {
		b.WriteByte(9)
		protocol.WriteLShort(b, uint16(len("Lore")))
		b.WriteString("Lore")
		b.WriteByte(8)
		protocol.WriteLInt(b, int32(len(lore)))
		for _, line := range lore {
			protocol.WriteLShort(b, uint16(len(line)))
			b.WriteString(line)
		}
	}

	b.WriteByte(0)
	b.WriteByte(0)
	return b.String()
}

func WriteSlot(b *bytes.Buffer, s Stack) {
	if s.Empty() {
		protocol.WriteSignedVarInt(b, 0)
		return
	}

	protocol.WriteSignedVarInt(b, s.ID)

	aux := ((s.Damage & 0x7fff) << 8) | (s.Count & 0xff)
	protocol.WriteSignedVarInt(b, aux)

	if len(s.Tag) > 0 && len(s.Tag) <= 32767 {
		protocol.WriteLShort(b, uint16(len(s.Tag)))
		b.WriteString(s.Tag)
	} else {
		protocol.WriteLShort(b, 0)
	}

	protocol.WriteSignedVarInt(b, 0)
	protocol.WriteSignedVarInt(b, 0)
}
