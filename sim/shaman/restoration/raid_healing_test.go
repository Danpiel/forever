package restoration

import (
	"testing"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/siml"
)

// The healing of the page's default setup with the Raid healing assignment of a 10-player group: nine target
// dummies, four in the shaman's party and five in a second one. "Tank" heals with the Tank healing assignment, on the
// tank-healing rotation.
func TestRestorationShamanRaidHealing(t *testing.T) {
	const dir = "../../../ui/specs/shaman/restoration/"
	core.RunTestSuite(t, t.Name(), []core.TestGenerator{
		&core.SingleDpsTestGenerator{Name: "Default", Request: raidHealingSetup(t, dir+"defaults.siml", "")},
		&core.SingleDpsTestGenerator{Name: "Tank", Request: tankHealingSetup(t, raidHealingSetup(t, dir+"defaults.siml", ""), dir+"apls/tank_healing.apl.siml")},
	})
}

// The raid sim of a defaults.siml, with a preset build loaded over it when build names one.
func raidHealingSetup(t *testing.T, defaultsPath, buildPath string) *proto.RaidSimRequest {
	t.Helper()
	defaults, err := siml.ReadFile(defaultsPath)
	if err != nil {
		t.Fatal(err)
	}
	settings := defaults.Settings
	if buildPath != "" {
		build, err := siml.ReadFile(buildPath)
		if err != nil {
			t.Fatal(err)
		}
		siml.LoadBuild(settings, build.Settings)
	}
	player := settings.GetPlayer()
	player.Class = proto.Class_ClassShaman
	raid := core.SinglePlayerRaidProto(player, settings.GetPartyBuffs(), settings.GetRaidBuffs(), settings.GetDebuffs())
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
