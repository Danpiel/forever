package healer

import (
	"testing"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/siml"
)

// The healing of the page's default setup (Holy) and of the Disc preset build over it, with the Raid healing
// assignment of a 10-player group: nine target dummies, four in the priest's party and five in a second one.
func TestHealerPriestRaidHealing(t *testing.T) {
	const dir = "../../../ui/specs/priest/healer/"
	core.RunTestSuite(t, t.Name(), []core.TestGenerator{
		&core.SingleDpsTestGenerator{Name: "Holy", Request: raidHealingSetup(t, dir+"defaults.siml", "")},
		&core.SingleDpsTestGenerator{Name: "Disc", Request: raidHealingSetup(t, dir+"defaults.siml", dir+"builds/disc.siml")},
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
	player.Class = proto.Class_ClassPriest
	raid := core.SinglePlayerRaidProto(player, settings.GetPartyBuffs(), settings.GetRaidBuffs(), settings.GetDebuffs())
	raid.Parties = append(raid.Parties, &proto.Party{})
	raid.TargetDummies = settings.GetTargetDummies()
	return &proto.RaidSimRequest{
		Raid:       raid,
		Encounter:  settings.GetEncounter(),
		SimOptions: core.DefaultSimTestOptions,
	}
}
