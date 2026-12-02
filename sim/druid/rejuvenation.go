package druid

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

func (druid *Druid) registerRejuvenation(_ int32, rank *spelldata.Spell) {
	tick := rank.PeriodicEffect()

	config := spelldata.SpellConfig(&druid.Unit, rank, spelldata.Magic(core.ProcMaskSpellHealing))
	config.Hot = druid.hotConfig(rank, tick, spelldata.RankLabel(rank, &druid.Unit))
	druid.bloomOnExpire(&config.Hot.Aura)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		spell.Hot(druid.healTarget(target)).Apply(sim)
	}

	spell := druid.RegisterSpell(config)
	druid.Rejuvenation = append(druid.Rejuvenation, spell)
	druid.swiftmendHots = append(druid.swiftmendHots, druidHot{spell: spell, tick: tick})
}
