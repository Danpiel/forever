package druid

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

var swiftmendRank = spellData.Swiftmend.Highest()

// Heals a target that holds the druid's Rejuvenation or Regrowth for the whole of that heal over time, every tick
// of its full duration at the +healing and multipliers in force. The Forever tooltip does not consume the heal over
// time, so it stays; with both up, the larger of the two is taken. The amount carries the heal over time's own
// multipliers, so Swiftmend's are skipped and only the target's apply.
func (druid *Druid) applySwiftmend() {
	if !druid.Talents.Swiftmend {
		return
	}

	config := spelldata.SpellConfig(&druid.Unit, swiftmendRank, spelldata.Magic(core.ProcMaskSpellHealing))
	config.Flags |= core.SpellFlagIgnoreAttackerModifiers
	config.ExtraCastCondition = func(_ *core.Simulation, target *core.Unit) bool {
		return druid.swiftmendAmount(druid.healTarget(target)) > 0
	}
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		target = druid.healTarget(target)
		spell.CalcAndDealHealing(sim, target, druid.swiftmendAmount(target), spell.OutcomeHealingCrit)
	}
	druid.Swiftmend = druid.RegisterSpell(config)
}

func (druid *Druid) swiftmendAmount(target *core.Unit) float64 {
	amount := 0.0
	for _, hot := range druid.swiftmendHots {
		dot := hot.spell.Hot(target)
		if dot == nil || !dot.IsActive() {
			continue
		}
		perTick := (hot.tick.Average() + dot.BonusCoefficient*hot.spell.HealingPower(target)) * dot.CasterPeriodicHealingMultiplier()
		amount = max(amount, perTick*float64(dot.ExpectedTickCount()))
	}
	return amount
}
