package druid

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
	"github.com/wowsims/forever/sim/core/stats"
)

var bloomRank = spellData.Bloom.Highest()

// When a Rejuvenation or Regrowth runs its full duration, the target is healed for the share of the druid's Spirit
// that effect 1 holds (100%). Effect 2's share (50%) is for a dispel, which the sim never casts. The heal's crit is
// not measured; it crits as the druid's other direct heals do.
func (druid *Druid) applyBloom() {
	if !druid.Talents.Bloom {
		return
	}

	spiritShare := bloomRank.EffectN(1).Percent()

	config := spelldata.SpellConfig(&druid.Unit, bloomRank,
		spelldata.Magic(core.ProcMaskSpellHealing), spelldata.Proc(), spelldata.Triggered())
	// The talent states no defense type in game files; the heal is a magic one like the heals it follows.
	config.DefenseType = core.DefenseTypeMagic
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		spell.CalcAndDealHealing(sim, target, spiritShare*druid.GetStat(stats.Spirit), spell.OutcomeHealingCrit)
	}
	druid.bloom = druid.RegisterSpell(config)
}

// Bloom's heal on the target of a heal over time that ends at its own expiry, not when a recast or a higher rank
// replaces it or the encounter ends.
func (druid *Druid) bloomOnExpire(config *core.Aura) {
	if druid.bloom == nil {
		return
	}
	config.OnExpire = func(aura *core.Aura, sim *core.Simulation) {
		if aura.ExpiresAt() <= sim.CurrentTime {
			druid.bloom.Cast(sim, aura.Unit)
		}
	}
}
