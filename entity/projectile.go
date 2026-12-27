//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package entity

import "time"

type Arrow struct {
	Base
	OwnerEID   int64
	Damage     float32
	Punch      int16
	Flame      bool
	Critical   bool
	Spawned    time.Time
	InGround   bool
	GroundedAt time.Time
}
