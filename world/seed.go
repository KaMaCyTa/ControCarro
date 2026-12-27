//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package world

import (
	"crypto/rand"
	"encoding/binary"
	"time"
)

func ConfiguredSeed(configured int64, creating bool) int64 {
	if configured != 0 || !creating {
		return configured
	}
	var data [8]byte
	if _, err := rand.Read(data[:]); err == nil {
		if seed := int64(binary.LittleEndian.Uint64(data[:])); seed != 0 {
			return seed
		}
	}

	return time.Now().UnixNano() | 1
}
