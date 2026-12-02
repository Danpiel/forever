package druid

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/stats"
)

func (druid *Druid) registerRestorationTalents() {
	// Tier 1
	druid.applyNaturesFocus()
	druid.applyHeartOfTheWild()

	// Tier 2
	druid.applyNaturalist()
	druid.applyReflection()
	druid.applyNaturalShapeshifter()

	// Tier 3
	druid.applySubtlety()
	druid.applyGiftOfNature()
	druid.applyBloom()

	// Tier 4
	druid.applyTranquilSpirit()
	druid.applyImprovedRejuvenation()
	druid.applySwiftmend()

	// Tier 5
	druid.applyNaturesSwiftness()
	druid.applyLivingSpirit()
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
	druid.parseTalent(druid.Talents.HeartOfTheWild, spellData.HeartOfTheWild)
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

func (druid *Druid) applyNaturalShapeshifter() {
	druid.parseTalent(druid.Talents.NaturalShapeshifter, spellData.NaturalShapeshifter)
}

func (druid *Druid) applyNaturalist() {
	druid.parseTalent(druid.Talents.Naturalist, spellData.Naturalist)
}

func (druid *Druid) applySubtlety() {
	druid.parseTalent(druid.Talents.Subtlety, spellData.Subtlety)
}

func (druid *Druid) applyLivingSpirit() {
	druid.parseTalent(druid.Talents.LivingSpirit, spellData.LivingSpirit)
}

// The chance a hit does not push back a hardcast of the spells its class flags name.
func (druid *Druid) applyNaturesFocus() {
	druid.parseTalent(druid.Talents.NaturesFocus, spellData.NaturesFocus)
}

func (druid *Druid) applyReflection() {
	druid.parseTalent(druid.Talents.Reflection, spellData.Reflection)
}

// The healing of Healing Touch, Regrowth and Tranquility, and the ticks of Rejuvenation and Regrowth.
func (druid *Druid) applyGiftOfNature() {
	druid.parseTalent(druid.Talents.GiftOfNature, spellData.GiftOfNature)
}

// The mana cost of Healing Touch and Tranquility.
func (druid *Druid) applyTranquilSpirit() {
	druid.parseTalent(druid.Talents.TranquilSpirit, spellData.TranquilSpirit)
}

// Rejuvenation's ticks.
func (druid *Druid) applyImprovedRejuvenation() {
	druid.parseTalent(druid.Talents.ImprovedRejuvenation, spellData.ImprovedRejuvenation)
}

// Tranquility's threat and cooldown.
func (druid *Druid) applyImprovedTranquility() {
	druid.parseTalent(druid.Talents.ImprovedTranquility, spellData.ImprovedTranquility)
}

// Regrowth's critical strike chance.
func (druid *Druid) applyImprovedRegrowth() {
	druid.parseTalent(druid.Talents.ImprovedRegrowth, spellData.ImprovedRegrowth)
}

// The talent teaches Wild Growth, whose ranks RegisterHealingSpells registers with the other heals.
func (druid *Druid) applyWildGrowth() {
}
