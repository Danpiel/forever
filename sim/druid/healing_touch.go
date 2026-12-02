package druid

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

func (druid *Druid) registerHealingTouch(_ int32, rank *spelldata.Spell) {
	heal := rank.HealEffect()

	config := spelldata.SpellConfig(&druid.Unit, rank, spelldata.Magic(core.ProcMaskSpellHealing))
	config.BonusCoefficient *= druid.downrankMultiplier(rank)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		spell.CalcAndDealHealing(sim, druid.healTarget(target), heal.Average(), spell.OutcomeHealingCrit)
	}

	druid.HealingTouch = append(druid.HealingTouch, druid.RegisterSpell(config))
}
