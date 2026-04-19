package timeline

import (
	"math"
	"sort"

	"github.com/osm/quake/demo/mvd/event"

	"github.com/osm/mvdviz/internal/model"
)

const (
	maxTakenItemDistanceSq      = 256 * 256
	maxInferredPickupDistanceSq = 96 * 96
	megaHealthCode              = "MH"
)

func BuildItemTimers(
	ktxEvents []event.KTXEvent,
	samplesByPlayer map[string][]model.FrameSample,
	items []model.MapItem,
) map[int][]model.ItemTimerState {
	if len(ktxEvents) == 0 || len(items) == 0 {
		return nil
	}

	itemByID := make(map[int]model.MapItem, len(items))
	for _, item := range items {
		itemByID[item.Entity] = item
	}

	groupedSamplesByEdict := samplesByEdict(samplesByPlayer)
	ktxEntityToItem := make(map[int]int)
	out := make(map[int][]model.ItemTimerState)

	for _, ev := range ktxEvents {
		switch ev.Action {
		case event.KTXActionTook:
			itemID, ok := ktxEntityToItem[ev.Entity]
			if !ok {
				best, found := inferTakenItem(ev, groupedSamplesByEdict, items)
				if !found {
					continue
				}
				itemID = best.Entity
				ktxEntityToItem[ev.Entity] = itemID
			}

			item := itemByID[itemID]
			respawn := inferRespawnSeconds(item, ev.Seconds)
			if respawn <= 0 {
				if item.Code == megaHealthCode {
					hiddenEnd := inferMegaHiddenEnd(
						ktxEvents,
						ev,
						groupedSamplesByEdict[ev.PlayerEdict],
					)
					out[itemID] = append(out[itemID], model.ItemTimerState{
						Time:      ev.Time,
						Entity:    itemID,
						End:       hiddenEnd,
						ShowTimer: false,
					})
				}
				continue
			}

			out[itemID] = append(out[itemID], model.ItemTimerState{
				Time:      ev.Time,
				Entity:    itemID,
				End:       ev.Time + respawn,
				ShowTimer: true,
			})

		case event.KTXActionTimer:
			itemID, ok := ktxEntityToItem[ev.Entity]
			if !ok || ev.Seconds <= 0 {
				continue
			}
			out[itemID] = append(out[itemID], model.ItemTimerState{
				Time:      ev.Time,
				Entity:    itemID,
				End:       ev.Time + ev.Seconds,
				ShowTimer: true,
			})
		}
	}

	return out
}

func BuildInferredItemTimers(
	samples []model.FrameSample,
	items []model.MapItem,
) map[int][]model.ItemTimerState {
	if len(samples) == 0 || len(items) == 0 {
		return nil
	}

	nextAvailableAt := make(map[int]float64, len(items))
	out := make(map[int][]model.ItemTimerState)

	for _, sample := range samples {
		bestItem, found := nearestAvailableItem(sample, items, nextAvailableAt)
		if !found {
			continue
		}

		respawnSeconds := inferRespawnSeconds(bestItem, 0)
		if respawnSeconds <= 0 {
			continue
		}

		nextAvailableAt[bestItem.Entity] = sample.Time + respawnSeconds
		out[bestItem.Entity] = append(out[bestItem.Entity], model.ItemTimerState{
			Time:      sample.Time,
			Entity:    bestItem.Entity,
			End:       sample.Time + respawnSeconds,
			ShowTimer: true,
		})
	}

	if len(out) == 0 {
		return nil
	}
	return out
}

func nearestAvailableItem(
	sample model.FrameSample,
	items []model.MapItem,
	nextAvailableAt map[int]float64,
) (model.MapItem, bool) {
	bestDist := math.MaxFloat64
	var bestItem model.MapItem
	found := false

	for _, item := range items {
		if sample.Time < nextAvailableAt[item.Entity] {
			continue
		}

		dx := sample.X - item.X
		dy := sample.Y - item.Y
		dz := sample.Z - item.Z
		dist := dx*dx + dy*dy + dz*dz
		if dist > maxInferredPickupDistanceSq || dist >= bestDist {
			continue
		}

		bestDist = dist
		bestItem = item
		found = true
	}

	return bestItem, found
}

func inferMegaHiddenEnd(
	ktxEvents []event.KTXEvent,
	took event.KTXEvent,
	playerSamples []model.FrameSample,
) float64 {
	timerStart := math.Inf(1)
	for _, ev := range ktxEvents {
		if ev.Time < took.Time {
			continue
		}
		if ev.Action == event.KTXActionTimer &&
			ev.Entity == took.Entity &&
			ev.Seconds > 0 {
			timerStart = ev.Time
			break
		}
	}

	healthDrop, died := firstMegaHealthDrop(playerSamples, took.Time)
	if !math.IsInf(timerStart, 1) {
		return timerStart
	}
	if healthDrop > 0 {
		if died && healthDrop < took.Time+5 {
			return took.Time + 5
		}
		return healthDrop
	}
	return math.Inf(1)
}

func firstMegaHealthDrop(samples []model.FrameSample, start float64) (float64, bool) {
	if len(samples) == 0 {
		return 0, false
	}

	startIdx := sort.Search(len(samples), func(i int) bool {
		return samples[i].Time >= start
	})
	for i := startIdx; i < len(samples); i++ {
		if samples[i].Health <= 0 {
			return samples[i].Time, true
		}
		if samples[i].Health < 100 {
			return samples[i].Time, false
		}
	}
	return 0, false
}

func inferTakenItem(
	ev event.KTXEvent,
	samplesByEdict map[int][]model.FrameSample,
	items []model.MapItem,
) (model.MapItem, bool) {
	candidates := candidateItemsForRespawn(items, ev.Seconds)
	if len(candidates) == 0 {
		candidates = items
	}

	var samples []model.FrameSample
	if ev.PlayerEdict > 0 {
		samples = samplesByEdict[ev.PlayerEdict]
	}
	if len(samples) == 0 {
		return model.MapItem{}, false
	}

	sample, ok := sampleAtOrBefore(samples, ev.Time)
	if !ok {
		return model.MapItem{}, false
	}

	bestDist := math.MaxFloat64
	var best model.MapItem
	found := false
	for _, item := range candidates {
		dx := sample.X - item.X
		dy := sample.Y - item.Y
		dz := sample.Z - item.Z
		dist := dx*dx + dy*dy + dz*dz
		if dist < bestDist {
			bestDist = dist
			best = item
			found = true
		}
	}
	if !found || bestDist > maxTakenItemDistanceSq {
		return model.MapItem{}, false
	}
	return best, true
}

func candidateItemsForRespawn(items []model.MapItem, seconds float64) []model.MapItem {
	var out []model.MapItem

	respawnSeconds := int(math.Round(seconds))
	if respawnSeconds == 0 {
		for _, item := range items {
			if item.Code == megaHealthCode {
				out = append(out, item)
			}
		}
		if len(out) == 0 {
			return items
		}
		return out
	}

	for _, item := range items {
		if item.RespawnTime == respawnSeconds {
			out = append(out, item)
		}
	}
	if len(out) == 0 {
		return items
	}
	return out
}

func inferRespawnSeconds(item model.MapItem, seconds float64) float64 {
	if seconds > 0 {
		return seconds
	}
	if item.Code == megaHealthCode {
		return 0
	}
	return float64(item.RespawnTime)
}

func samplesByEdict(
	samplesByPlayer map[string][]model.FrameSample,
) map[int][]model.FrameSample {
	out := make(map[int][]model.FrameSample)
	for _, playerSamples := range samplesByPlayer {
		for _, sample := range playerSamples {
			if sample.Edict > 0 {
				out[sample.Edict] = append(out[sample.Edict], sample)
			}
		}
	}
	return out
}
