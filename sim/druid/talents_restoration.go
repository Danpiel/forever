package druid

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
	"github.com/wowsims/forever/sim/core/stats"
)

func (druid *Druid) registerRestorationTalents() {
	// Tier 1
	// The chance a hit does not push back a hardcast of the spells its class flags name.
	spelldata.ParseStatic(&druid.Character, spellData.NaturesFocus.Rank(druid.Talents.NaturesFocus))
	druid.applyHeartOfTheWild()

	// Tier 2
	spelldata.ParseStatic(&druid.Character, spellData.Naturalist.Rank(druid.Talents.Naturalist))
	spelldata.ParseStatic(&druid.Character, spellData.Reflection.Rank(druid.Talents.Reflection))
	spelldata.ParseStatic(&druid.Character, spellData.NaturalShapeshifter.Rank(druid.Talents.NaturalShapeshifter))

	// Tier 3
	spelldata.ParseStatic(&druid.Character, spellData.Subtlety.Rank(druid.Talents.Subtlety))
	druid.applyGiftOfNature()
	druid.applyBloom()

	// Tier 4
	druid.applyTranquilSpirit()
	druid.applyImprovedRejuvenation()
	druid.applySwiftmend()

	// Tier 5
	druid.applyNaturesSwiftness()
	spelldata.ParseStatic(&druid.Character, spellData.LivingSpirit.Rank(druid.Talents.LivingSpirit))
	druid.applyImprovedTranquility()

	// Tier 6
	druid.applyImprovedRegrowth()

	// Tier 7
	druid.applyWildGrowth()
}

func (druid *Druid) applyHeartOfTheWild() {
	if druid.Talents.HeartOfTheWild == 0 {
		return
	}
	// The bear Stamina ($s2) and cat Strength ($s3) are dummies the forms carry.
	spelldata.ParseStatic(&druid.Character, spellData.HeartOfTheWild.Rank(druid.Talents.HeartOfTheWild))
	row := spellData.HeartOfTheWild.Rank(druid.Talents.HeartOfTheWild)
	strength := druid.NewDynamicMultiplyStat(stats.Strength, 1+row.EffectN(3).Percent())
	if druid.CatFormAura != nil {
		druid.CatFormAura.AttachStatDependency(strength)
	}
	stamina := druid.NewDynamicMultiplyStat(stats.Stamina, 1+row.EffectN(2).Percent())
	for _, aura := range []*core.Aura{druid.BearFormAura, druid.DireBearFormAura} {
		if aura != nil {
			aura.AttachStatDependency(stamina)
		}
	}
}

// The healing of Healing Touch, Regrowth and Tranquility, and the ticks of Rejuvenation and Regrowth.
func (druid *Druid) applyGiftOfNature() {
	spelldata.ParseStatic(&druid.Character, spellData.GiftOfNature.Rank(druid.Talents.GiftOfNature))
}

// The mana cost of Healing Touch and Tranquility.
func (druid *Druid) applyTranquilSpirit() {
	spelldata.ParseStatic(&druid.Character, spellData.TranquilSpirit.Rank(druid.Talents.TranquilSpirit))
}

// Rejuvenation's ticks.
func (druid *Druid) applyImprovedRejuvenation() {
	spelldata.ParseStatic(&druid.Character, spellData.ImprovedRejuvenation.Rank(druid.Talents.ImprovedRejuvenation))
}

// Tranquility's threat and cooldown.
func (druid *Druid) applyImprovedTranquility() {
	spelldata.ParseStatic(&druid.Character, spellData.ImprovedTranquility.Rank(druid.Talents.ImprovedTranquility))
}

// Regrowth's critical strike chance.
func (druid *Druid) applyImprovedRegrowth() {
	spelldata.ParseStatic(&druid.Character, spellData.ImprovedRegrowth.Rank(druid.Talents.ImprovedRegrowth))
}

// The talent teaches Wild Growth, whose ranks RegisterHealingSpells registers with the other heals.
func (druid *Druid) applyWildGrowth() {
}
