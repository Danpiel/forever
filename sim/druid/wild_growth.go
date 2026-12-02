package druid

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

// A heal over time on the target and every player of its party. The tooltip front-loads the ticks ("applied
// quickly at first, and slows down"); the game files state one tick amount and no slope, so every tick heals the
// same and only the timing of the total differs.
func (druid *Druid) registerWildGrowth(_ int32, rank *spelldata.Spell) {
	tick := rank.PeriodicEffect()

	config := spelldata.SpellConfig(&druid.Unit, rank, spelldata.Magic(core.ProcMaskSpellHealing))
	config.Hot = druid.hotConfig(rank, tick, spelldata.RankLabel(rank, &druid.Unit))
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		target = druid.healTarget(target)
		spell.Hot(target).Apply(sim)
		for _, agent := range druid.partyOf(target).Players {
			if member := &agent.GetCharacter().Unit; member != target && member.IsEnabled() {
				spell.Hot(member).Apply(sim)
			}
		}
	}

	druid.WildGrowth = append(druid.WildGrowth, druid.RegisterSpell(config))
}
