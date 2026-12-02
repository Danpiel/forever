package druid

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/dbcenums"
	"github.com/wowsims/forever/sim/core/spelldata"
)

// A channel whose party aura heals every member of the druid's party on each tick. Every member counts as in its
// 20 yards. The heal is an E_APPLY_AREA_AURA_PARTY, which PeriodicEffect does not read, so the aura is named.
func (druid *Druid) registerTranquility(_ int32, rank *spelldata.Spell) {
	tick := rank.Effect(dbcenums.A_PERIODIC_HEAL, 0)

	config := spelldata.SpellConfig(&druid.Unit, rank, spelldata.Magic(core.ProcMaskSpellHealing))
	config.Hot = druid.hotConfig(rank, tick)
	config.Hot.SelfOnly = true
	healTick := config.Hot.OnTick
	config.Hot.OnTick = func(sim *core.Simulation, _ *core.Unit, dot *core.Dot) {
		for _, member := range partyHealTargets(druid.Party) {
			healTick(sim, member, dot)
		}
	}
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
		spell.SelfHot().Apply(sim)
	}

	druid.Tranquility = append(druid.Tranquility, druid.RegisterSpell(config))
}
