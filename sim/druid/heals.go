package druid

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

// A Rejuvenation or Regrowth rank with the tick it heals for, which Swiftmend reads.
type druidHot struct {
	spell *DruidSpell
	tick  *spelldata.Effect
}

// The Restoration druid's heals. The feral and Balance specs do not register them.
func (druid *Druid) RegisterHealingSpells() {
	spellData.HealingTouch.Each(druid.registerHealingTouch)
	spellData.Rejuvenation.Each(druid.registerRejuvenation)
	spellData.Regrowth.Each(druid.registerRegrowth)
	spellData.Tranquility.Each(druid.registerTranquility)
	if druid.Talents.WildGrowth {
		spellData.WildGrowth.Each(druid.registerWildGrowth)
	}
}

func (druid *Druid) healTarget(target *core.Unit) *core.Unit {
	if target == nil || target.Type == core.EnemyUnit {
		return &druid.Unit
	}
	return target
}

// The share of its +healing coefficient a heal rank keeps: 5% less for each level the caster is past the rank's
// MaxLevel + 12, down to a tenth. EV-0243 measures it on the priest's heals; the druid's heals are taken to follow
// the same rule, unmeasured.
func (druid *Druid) downrankMultiplier(rank *spelldata.Spell) float64 {
	if rank.MaxLevel == 0 { // The game files' "no cap".
		return 1
	}
	return min(max(float64(32+int32(rank.MaxLevel)-druid.Level)/20, 0.1), 1)
}

// The party a heal on the target reaches: the target's own, or the druid's when the target is not a player.
func (druid *Druid) partyOf(target *core.Unit) *core.Party {
	if agent := druid.Env.Raid.GetPlayerFromUnit(target); agent != nil {
		return agent.GetCharacter().Party
	}
	return druid.Party
}

// Every enabled member of the party and their pets, guardians left out.
func partyHealTargets(party *core.Party) []*core.Unit {
	targets := make([]*core.Unit, 0, len(party.PlayersAndPets))
	for _, agent := range party.PlayersAndPets {
		if pet, isPet := agent.(core.PetAgent); isPet && pet.GetPet().IsGuardian() {
			continue
		}
		if member := &agent.GetCharacter().Unit; member.IsEnabled() {
			targets = append(targets, member)
		}
	}
	return targets
}

// A heal over time of the druid's on a friendly target: each tick heals at the stats in force at the tick, and
// crits where the spell lets a periodic effect crit.
func (druid *Druid) hotConfig(rank *spelldata.Spell, tick *spelldata.Effect, opts ...spelldata.AuraOpt) core.DotConfig {
	outcome := func(dot *core.Dot) core.OutcomeApplier { return dot.OutcomeTick }
	if rank.PeriodicCanCrit() && !rank.CannotCrit() {
		outcome = func(dot *core.Dot) core.OutcomeApplier { return dot.Spell.OutcomeTickHealingCrit }
	}

	config := spelldata.DotConfig(rank, tick, opts...)
	config.BonusCoefficient *= druid.downrankMultiplier(rank)
	config.OnTick = func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
		dot.Spell.CalcAndDealPeriodicHealing(sim, target, tick.Average(), outcome(dot))
	}
	return config
}
