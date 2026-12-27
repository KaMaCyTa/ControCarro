//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package packet

import "bytes"

func writePlayerSpawnMetadata(b *bytes.Buffer, name string) {
	flags := int64(1)<<DataFlagCanShowNametag | int64(1)<<DataFlagAlwaysShowNametag
	writeEntityMetadataWithFlags(b, true, true, name, flags)
}
