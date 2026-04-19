package timeline

import (
	"github.com/osm/quake/demo/mvd/event"

	"github.com/osm/mvdviz/internal/model"
)

const (
	backpackRLBits = 32
	backpackLGBits = 64
)

func BuildBackpackTimeline(
	ktxEvents []event.KTXEvent,
	samplesByPlayer map[string][]model.FrameSample,
) []model.BackpackState {
	if len(ktxEvents) == 0 {
		return nil
	}

	groupedSamplesByEdict := samplesByEdict(samplesByPlayer)
	var out []model.BackpackState

	for _, ev := range ktxEvents {
		switch ev.Action {
		case event.KTXActionDrop:
			weapon := backpackWeaponCode(ev.ItemBits)
			if weapon == "" || ev.PlayerEdict <= 0 {
				continue
			}
			sample, ok := sampleAtOrBefore(groupedSamplesByEdict[ev.PlayerEdict], ev.Time)
			if !ok {
				continue
			}
			out = append(out, model.BackpackState{
				Entity: ev.Entity,
				Start:  ev.Time,
				End:    ev.Time + model.BackpackLifetimeSeconds,
				X:      sample.X,
				Y:      sample.Y,
				Weapon: weapon,
				Player: sample.Player,
			})

		case event.KTXActionBackpackPickup:
			for i := len(out) - 1; i >= 0; i-- {
				state := &out[i]
				if state.Entity != ev.Entity {
					continue
				}
				if ev.Time < state.Start || ev.Time >= state.End {
					continue
				}
				state.End = ev.Time
				break
			}
		}
	}

	filtered := out[:0]
	for _, state := range out {
		if state.End > state.Start {
			filtered = append(filtered, state)
		}
	}
	return filtered
}

func backpackWeaponCode(bits int) string {
	switch bits {
	case backpackRLBits:
		return "RL"
	case backpackLGBits:
		return "LG"
	default:
		return ""
	}
}
