package druid

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

// One spell carries the heal and the heal over time, so a SPELLMOD_DAMAGE (the heal) and a SPELLMOD_DOT (the
// ticks) that both name Regrowth, as Gift of Nature does, each reach their own half.
func (druid *Druid) registerRegrowth(_ int32, rank *spelldata.Spell) {
	heal := rank.HealEffect()
	tick := rank.PeriodicEffect()

	config := spelldata.SpellConfig(&druid.Unit, rank, spelldata.Magic(core.ProcMaskSpellHealing))
	config.BonusCoefficient *= druid.downrankMultiplier(rank)
	config.Hot = druid.hotConfig(rank, tick, spelldata.RankLabel(rank, &druid.Unit))
	druid.bloomOnExpire(&config.Hot.Aura)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		target = druid.healTarget(target)
		spell.CalcAndDealHealing(sim, target, heal.Average(), spell.OutcomeHealingCrit)
		spell.Hot(target).Apply(sim)
	}

	spell := druid.RegisterSpell(config)
	druid.Regrowth = append(druid.Regrowth, spell)
	druid.swiftmendHots = append(druid.swiftmendHots, druidHot{spell: spell, tick: tick})
}
