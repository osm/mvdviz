package timeline

import (
	"strings"

	"github.com/osm/quake/demo/mvd/event"

	"github.com/osm/mvdviz/internal/model"
)

func PlayerStates(events []event.Event) []event.PlayerState {
	playerStates := make([]event.PlayerState, 0, len(events))
	for _, entry := range events {
		if entry.State != nil {
			playerStates = append(playerStates, *entry.State)
		}
	}
	return playerStates
}

func KTXEvents(events []event.Event) []event.KTXEvent {
	ktxEvents := make([]event.KTXEvent, 0, len(events))
	for _, entry := range events {
		if entry.KTX != nil {
			ktxEvents = append(ktxEvents, *entry.KTX)
		}
	}
	return ktxEvents
}

func Frags(events []event.Event) []event.Frag {
	frags := make([]event.Frag, 0, len(events))
	for _, entry := range events {
		if entry.Frag != nil {
			frags = append(frags, *entry.Frag)
		}
	}
	return frags
}

func Damages(events []event.Event) []event.Damage {
	damages := make([]event.Damage, 0, len(events))
	for _, entry := range events {
		if entry.Damage != nil {
			damages = append(damages, *entry.Damage)
		}
	}
	return damages
}

func Shots(events []event.Event) []event.Shot {
	shots := make([]event.Shot, 0, len(events))
	for _, entry := range events {
		if entry.Shot != nil {
			shots = append(shots, *entry.Shot)
		}
	}
	return shots
}

func ProjectileSamples(events []event.Event) []model.ProjectileSample {
	projectiles := make([]model.ProjectileSample, 0, len(events))
	for _, entry := range events {
		if entry.Projectile == nil {
			continue
		}

		projectiles = append(projectiles, model.ProjectileSample{
			Time:   entry.Projectile.Time,
			Entity: entry.Projectile.Entity,
			Weapon: entry.Projectile.Weapon.Short,
			X:      float64(entry.Projectile.Pos.X),
			Y:      float64(entry.Projectile.Pos.Y),
			Z:      float64(entry.Projectile.Pos.Z),
		})
	}
	return projectiles
}

func TempEntities(events []event.Event) []event.TempEntity {
	tempEntities := make([]event.TempEntity, 0, len(events))
	for _, entry := range events {
		if entry.Temp != nil {
			tempEntities = append(tempEntities, *entry.Temp)
		}
	}
	return tempEntities
}

func inferLegacyFrameIndexes(states []event.PlayerState) ([]int, int) {
	frameIndexes := make([]int, len(states))

	frameIndex := 0
	seenPlayers := make(map[string]bool)
	for i, state := range states {
		playerKey := normalizeName(state.Player)
		if seenPlayers[playerKey] {
			frameIndex++
			clear(seenPlayers)
		}
		frameIndexes[i] = frameIndex
		seenPlayers[playerKey] = true
	}

	return frameIndexes, frameIndex + 1
}

func playerStateTimesVary(states []event.PlayerState) bool {
	firstTime := states[0].Time
	for _, state := range states[1:] {
		if state.Time != firstTime {
			return true
		}
	}
	return false
}

func DownsamplePlayerStates(
	states []event.PlayerState,
	sampleInterval float64,
) []event.PlayerState {
	if sampleInterval <= 0 {
		return states
	}

	lastInputPos := make(map[string]event.Vec3)
	lastKeptStateAt := make(map[string]float64)
	out := make([]event.PlayerState, 0, len(states))

	for _, state := range states {
		playerKey := normalizeName(state.Player)
		previousPos, hasPreviousPos := lastInputPos[playerKey]
		positionChanged := !hasPreviousPos || !previousPos.Equal(state.Pos)

		lastInputPos[playerKey] = state.Pos

		if !positionChanged {
			out = append(out, state)
			continue
		}

		if lastStateAt, ok := lastKeptStateAt[playerKey]; ok &&
			state.Time-lastStateAt < sampleInterval {
			continue
		}

		out = append(out, state)
		lastKeptStateAt[playerKey] = state.Time
	}

	return out
}

func PlayerStatesToFrameSamples(states []event.PlayerState) []model.FrameSample {
	out := make([]model.FrameSample, 0, len(states))
	for _, state := range states {
		out = append(out, model.FrameSample{
			Time:    state.Time,
			Edict:   state.Edict,
			Player:  state.Player,
			Team:    state.Team,
			X:       float64(state.Pos.X),
			Y:       float64(state.Pos.Y),
			Z:       float64(state.Pos.Z),
			Yaw:     float64(state.ViewAngles.Y),
			Frags:   state.Frags,
			Health:  state.Health,
			Armor:   state.Armor,
			HasSG:   state.HasSG,
			HasNG:   state.HasNG,
			HasSSG:  state.HasSSG,
			HasSNG:  state.HasSNG,
			HasGL:   state.HasGL,
			HasRL:   state.HasRL,
			HasLG:   state.HasLG,
			HasQuad: state.HasQuad,
			HasRing: state.HasRing,
			HasPent: state.HasPent,
		})
	}
	return out
}

func ClipSamplesToTimeRange(
	samples []model.FrameSample,
	startSeconds, endSeconds float64,
) []model.FrameSample {
	out := make([]model.FrameSample, 0, len(samples))
	for _, sample := range samples {
		if sample.Time < startSeconds {
			continue
		}
		if endSeconds >= 0 && sample.Time > endSeconds {
			continue
		}
		out = append(out, sample)
	}
	return out
}

func GroupSamplesByPlayer(
	samples []model.FrameSample,
) map[string][]model.FrameSample {
	out := make(map[string][]model.FrameSample)
	for _, sample := range samples {
		out[sample.Player] = append(out[sample.Player], sample)
	}
	return out
}

func normalizeName(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}
