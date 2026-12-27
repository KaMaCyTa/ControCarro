//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package combat

import "math"

type Cause uint8

const (
	CauseGeneric Cause = iota
	CauseEntityAttack
	CauseProjectile
	CauseFall
	CauseDrowning
	CauseSuffocation
	CauseFire
	CauseLava
	CauseCactus
	CauseVoid
	CauseStarvation
	CauseSuicide
	CauseFireTick
)

type Damage struct {
	Cause       Cause
	Amount      float32
	AttackerEID int64
	Knockback   float32
}

type Source = Damage

func New(cause Cause, amount float32) Damage { return Damage{Cause: cause, Amount: amount} }

func ReduceByArmor(amount float32, armorPoints int32) float32 {
	if amount <= 0 {
		return 0
	}
	if armorPoints < 0 {
		armorPoints = 0
	}
	if armorPoints > 20 {
		armorPoints = 20
	}
	return amount * (1 - float32(armorPoints)*0.04)
}

func RoundDamage(amount float32) float32 {
	if amount <= 0 {
		return 0
	}
	return float32(math.Round(float64(amount)))
}
