package restoration

import (
	"testing"

	"github.com/wowsims/forever/sim/common"
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/siml"
)

func init() {
	RegisterRestorationDruid()
	common.RegisterAllEffects()
}

// The Restoration page's default setup, all from defaults.siml: race, professions, talents, gear, rotation,
// consumables, buffs, target dummies and encounter.
var defaults = readDefaults()

func readDefaults() *siml.File {
	f, err := siml.ReadFile("../../../ui/specs/druid/restoration/defaults.siml")
	if err != nil {
		panic(err)
	}
	return f
}

// Pins the final character stats of the default gear, and the healing of the default rotation with the Raid
// healing assignment of a 10-player group: nine target dummies, four in the druid's party and five in a second
// one, and with the Tank healing assignment on the tank-healing rotation. The stats test's empty APL rotation and fake prepull (no SkipRotation) make it exercise a full environment
// reset, the path the UI's stats request takes.
func TestRestorationDruid(t *testing.T) {
	statsPlayer := defaultPlayer()
	statsPlayer.Rotation = &proto.APLRotation{Type: proto.APLRotation_TypeAPL}

	core.RunTestSuite(t, t.Name(), []core.TestGenerator{
		&core.SingleCharacterStatsTestGenerator{
			Name: "preraid",
			Request: &proto.ComputeStatsRequest{
				Raid: core.SinglePlayerRaidProto(statsPlayer, core.FullPartyBuffs, core.FullRaidBuffs, core.FullDebuffs),
			},
		},
		&core.SingleDpsTestGenerator{
			Name:    "RaidHealing10",
			Request: raidHealingRequest(),
		},
		&core.SingleDpsTestGenerator{
			Name:    "TankHealing10",
			Request: tankHealingSetup(t, raidHealingRequest(), "../../../ui/specs/druid/restoration/apls/tank_healing.apl.siml"),
		},
	})
}

func defaultPlayer() *proto.Player {
	player := defaults.Settings.GetPlayer()
	return core.WithSpec(
		&proto.Player{
			Class:              proto.Class_ClassDruid,
			Race:               player.GetRace(),
			Equipment:          defaults.Equipment(),
			Consumables:        player.GetConsumables(),
			Buffs:              player.GetBuffs(),
			TalentsString:      player.GetTalentsString(),
			Profession1:        player.GetProfession1(),
			Profession2:        player.GetProfession2(),
			Rotation:           defaults.Rotation(),
			DistanceFromTarget: player.GetDistanceFromTarget(),
			ReactionTimeMs:     player.GetReactionTimeMs(),
		},
		player.GetSpec(),
	)
}

func raidHealingRequest() *proto.RaidSimRequest {
	settings := defaults.Settings
	raid := core.SinglePlayerRaidProto(defaultPlayer(), settings.GetPartyBuffs(), settings.GetRaidBuffs(), settings.GetDebuffs())
	raid.Parties = append(raid.Parties, &proto.Party{})
	raid.TargetDummies = settings.GetTargetDummies()
	return &proto.RaidSimRequest{
		Raid:       raid,
		Encounter:  settings.GetEncounter(),
		SimOptions: core.DefaultSimTestOptions,
	}
}

// The request with the Tank healing assignment of a 10-player group: one target dummy, the tank, in the healer's
// party, healed by the rotation in apl.
func tankHealingSetup(t *testing.T, req *proto.RaidSimRequest, apl string) *proto.RaidSimRequest {
	t.Helper()
	f, err := siml.ReadFile(apl)
	if err != nil {
		t.Fatal(err)
	}
	req.Raid.Parties[0].Players[0].Rotation = f.Settings.GetPlayer().GetRotation()
	req.Raid.Parties = req.Raid.Parties[:1]
	req.Raid.TargetDummies = 1
	return req
}
