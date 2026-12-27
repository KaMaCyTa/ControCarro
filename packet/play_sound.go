//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package packet

import (
	"bytes"

	"ControCarro/protocol"
)

const PacketPlaySound byte = 0x57

func PlaySound(name string, x, y, z, volume, pitch float32) []byte {
	b := new(bytes.Buffer)
	b.WriteByte(PacketPlaySound)
	protocol.WriteString(b, name)
	protocol.WriteSignedVarInt(b, int32(x*8))
	protocol.WriteVarInt(b, uint32(int32(y*8)))
	protocol.WriteSignedVarInt(b, int32(z*8))
	protocol.WriteLFloat(b, volume)
	protocol.WriteLFloat(b, pitch)
	return b.Bytes()
}
