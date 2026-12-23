package users

import (
	"slices"
	"time"
)

// ComputeLevel follows the locked rule: LVL = 1 + floor(XP / 100).
func ComputeLevel(xp int) int {
	if xp < 0 {
		return 1
	}
	return 1 + xp/100
}

// ComputeLoyaltyTier matches the prototype loyalty thresholds on screen 08.
func ComputeLoyaltyTier(points int) string {
	switch {
	case points >= 25000:
		return "KATTAPPA"
	case points >= 10000:
		return "DIE-HARD"
	default:
		return "FAN"
	}
}

// CanChangeHero enforces the 7-day cooldown between hero changes.
func CanChangeHero(changedAt *time.Time, now time.Time) (bool, *time.Time) {
	if changedAt == nil {
		return true, nil
	}
	next := changedAt.Add(HeroChangeCooldown)
	if !now.Before(next) {
		return true, nil
	}
	return false, &next
}

func IsValidAvatarKey(key string) bool {
	return slices.Contains(AllowedAvatarKeySlice, key)
}