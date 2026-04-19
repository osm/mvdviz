package html

import (
	"fmt"
	"image"
	"math"
	"sort"

	"github.com/osm/quake/demo/mvd/event"
	"github.com/osm/quake/protocol"

	"github.com/osm/mvdviz/internal/model"
)

func buildViewerPolygons(
	faces []model.BSPFace,
	textureColors map[int]model.RGB,
	bounds model.RenderBounds,
	width, height int,
	rotate bool,
) []viewerPolygon {
	type horizontalPolygon struct {
		verts [][2]float64
		color model.RGB
		z     float64
	}

	horizontal := make([]horizontalPolygon, 0)

	for _, face := range faces {
		points := make([]image.Point, 0, len(face.Verts))
		verts := make([][2]float64, 0, len(face.Verts))
		zs := make([]float64, 0, len(face.Verts))

		for _, vertex := range face.Verts {
			x, y := worldToViewerPixel(
				float64(vertex.X),
				float64(vertex.Y),
				bounds,
				width,
				height,
				rotate,
			)
			points = append(points, image.Pt(x, y))
			verts = append(
				verts,
				[2]float64{float64(vertex.X), float64(vertex.Y)},
			)
			zs = append(zs, float64(vertex.Z))
		}

		if polygonPixelArea(points) < minPolygonArea {
			continue
		}

		zMin, zMax := zs[0], zs[0]
		for _, z := range zs[1:] {
			if z < zMin {
				zMin = z
			}
			if z > zMax {
				zMax = z
			}
		}

		if zMax-zMin >= horizontalPlaneTolerance || face.Special {
			continue
		}

		meanZ := 0.0
		for _, z := range zs {
			meanZ += z
		}
		meanZ /= float64(len(zs))

		horizontal = append(horizontal, horizontalPolygon{
			verts: verts,
			color: faceTextureColor(face.TextureIndex, textureColors),
			z:     meanZ,
		})
	}

	sort.Slice(horizontal, func(i, j int) bool {
		return horizontal[i].z < horizontal[j].z
	})

	out := make([]viewerPolygon, 0, len(horizontal))
	for _, polygon := range horizontal {
		out = append(out, viewerPolygon{
			Verts: polygon.verts,
			Color: [3]uint8{polygon.color.R, polygon.color.G, polygon.color.B},
		})
	}

	return out
}

func faceTextureColor(
	textureIndex int,
	textureColors map[int]model.RGB,
) model.RGB {
	if color, ok := textureColors[textureIndex]; ok {
		return color
	}

	return model.RGB{
		R: defaultSurfaceShade - 8,
		G: defaultSurfaceShade - 2,
		B: defaultSurfaceShade + 8,
	}
}

func buildViewerItems(items []model.MapItem) []viewerItem {
	out := make([]viewerItem, 0, len(items))
	for _, item := range items {
		out = append(out, viewerItem{
			Entity:      item.Entity,
			X:           item.X,
			Y:           item.Y,
			Z:           item.Z,
			Code:        item.Code,
			RespawnTime: item.RespawnTime,
		})
	}
	return out
}

func buildViewerItemTimers(
	itemTimers map[int][]model.ItemTimerState,
) map[string][]viewerItemTimer {
	out := make(map[string][]viewerItemTimer, len(itemTimers))
	for entity, timers := range itemTimers {
		key := fmt.Sprintf("%d", entity)
		viewerTimers := make([]viewerItemTimer, 0, len(timers))
		for _, timer := range timers {
			viewerTimers = append(viewerTimers, viewerItemTimer{
				Time:      timer.Time,
				End:       timer.End,
				ShowTimer: timer.ShowTimer,
			})
		}
		out[key] = viewerTimers
	}
	return out
}

func buildViewerBackpacks(backpacks []model.BackpackState) []viewerBackpack {
	out := make([]viewerBackpack, 0, len(backpacks))
	for _, backpack := range backpacks {
		out = append(out, viewerBackpack{
			Start:  backpack.Start,
			Hide:   backpack.End,
			End:    backpack.Start + model.BackpackLifetimeSeconds,
			X:      backpack.X,
			Y:      backpack.Y,
			Weapon: backpack.Weapon,
			Player: backpack.Player,
		})
	}
	return out
}

func buildViewerDamages(
	damages []event.Damage,
	clipStart, clipEnd float64,
) []viewerDamage {
	out := make([]viewerDamage, 0, len(damages))
	for _, damage := range damages {
		if damage.Time < clipStart || damage.Time > clipEnd {
			continue
		}

		amount := damage.Armor + damage.Blood
		if amount <= 0 {
			continue
		}

		out = append(out, viewerDamage{
			Time:   damage.Time,
			X:      float64(damage.Pos.X),
			Y:      float64(damage.Pos.Y),
			Amount: amount,
		})
	}
	return out
}

func buildViewerDeaths(
	frags []event.Frag,
	clipStart, clipEnd float64,
) []viewerDeath {
	out := make([]viewerDeath, 0, len(frags))
	for _, frag := range frags {
		if frag.Time < clipStart || frag.Time > clipEnd {
			continue
		}
		out = append(out, viewerDeath{
			Time:   frag.Time,
			X:      float64(frag.Pos.X),
			Y:      float64(frag.Pos.Y),
			Weapon: frag.Weapon.Short,
		})
	}
	return out
}

func buildProjectileSegments(
	projectileSamples []model.ProjectileSample,
	shots []event.Shot,
	tempEntities []event.TempEntity,
	clipStart, clipEnd float64,
) []viewerProjectileSegment {
	if len(projectileSamples) > 0 {
		return buildProjectileSegmentsFromSamples(
			projectileSamples,
			tempEntities,
			clipStart,
			clipEnd,
		)
	}

	const maxRocketFlightSeconds = 1.5

	explosionIndexes := make([]int, 0, len(tempEntities))
	for index, tempEntity := range tempEntities {
		if tempEntity.Kind == protocol.TEExplosion ||
			tempEntity.Kind == protocol.TETarExplosion {
			explosionIndexes = append(explosionIndexes, index)
		}
	}

	usedExplosions := make(map[int]bool)
	projectileSegments := make([]viewerProjectileSegment, 0)
	for _, shot := range shots {
		if shot.Weapon.Short != "RL" {
			continue
		}

		bestExplosionIndex := -1
		bestScore := math.MaxFloat64
		for _, explosionIndex := range explosionIndexes {
			if usedExplosions[explosionIndex] {
				continue
			}

			tempEntity := tempEntities[explosionIndex]
			delta := tempEntity.Time - shot.Time
			if delta < 0 || delta > maxRocketFlightSeconds {
				continue
			}

			dx := float64(tempEntity.Pos.X - shot.Pos.X)
			dy := float64(tempEntity.Pos.Y - shot.Pos.Y)
			distance := math.Hypot(dx, dy)
			if distance < 32 {
				continue
			}

			score := delta*800 + distance*0.15
			if score < bestScore {
				bestScore = score
				bestExplosionIndex = explosionIndex
			}
		}

		if bestExplosionIndex < 0 {
			continue
		}

		usedExplosions[bestExplosionIndex] = true
		explosion := tempEntities[bestExplosionIndex]
		if explosion.Time < clipStart || shot.Time > clipEnd {
			continue
		}

		projectileSegments = append(projectileSegments, viewerProjectileSegment{
			StartTime: shot.Time,
			EndTime:   explosion.Time,
			X:         float64(shot.Pos.X),
			Y:         float64(shot.Pos.Y),
			EndX:      float64(explosion.Pos.X),
			EndY:      float64(explosion.Pos.Y),
			Weapon:    shot.Weapon.Short,
		})
	}

	return projectileSegments
}

func buildProjectileSegmentsFromSamples(
	projectileSamples []model.ProjectileSample,
	tempEntities []event.TempEntity,
	clipStart, clipEnd float64,
) []viewerProjectileSegment {
	const maxProjectileGapSeconds = 0.5
	const maxProjectileLinkDistance = 700.0
	const maxExplosionAttachSeconds = 0.1
	const maxExplosionAttachDistance = 48.0

	if len(projectileSamples) < 2 {
		return nil
	}

	samplesByEntity := make(map[int][]model.ProjectileSample)
	for _, sample := range projectileSamples {
		if sample.Weapon != "RL" && sample.Weapon != "GL" {
			continue
		}
		samplesByEntity[sample.Entity] = append(samplesByEntity[sample.Entity], sample)
	}

	segments := make([]viewerProjectileSegment, 0, len(projectileSamples)-1)
	for _, samples := range samplesByEntity {
		lastSegmentIndex := -1
		finalizeRun := func() {
			if lastSegmentIndex < 0 {
				return
			}
			attachGrenadeExplosion(
				&segments[lastSegmentIndex],
				tempEntities,
				maxExplosionAttachSeconds,
				maxExplosionAttachDistance,
			)
			lastSegmentIndex = -1
		}

		for index := 1; index < len(samples); index++ {
			previous := samples[index-1]
			current := samples[index]
			if previous.Time == current.Time {
				continue
			}
			deltaTime := current.Time - previous.Time
			if deltaTime <= 0 || deltaTime > maxProjectileGapSeconds {
				finalizeRun()
				continue
			}
			if current.Time < clipStart || previous.Time > clipEnd {
				finalizeRun()
				continue
			}
			distance := math.Hypot(current.X-previous.X, current.Y-previous.Y)
			if distance > maxProjectileLinkDistance {
				finalizeRun()
				continue
			}

			segments = append(segments, viewerProjectileSegment{
				StartTime: previous.Time,
				EndTime:   current.Time,
				X:         previous.X,
				Y:         previous.Y,
				EndX:      current.X,
				EndY:      current.Y,
				Weapon:    current.Weapon,
			})
			lastSegmentIndex = len(segments) - 1
		}

		finalizeRun()
	}

	sort.Slice(segments, func(i, j int) bool {
		if segments[i].StartTime == segments[j].StartTime {
			return segments[i].EndTime < segments[j].EndTime
		}
		return segments[i].StartTime < segments[j].StartTime
	})

	return segments
}

func attachGrenadeExplosion(
	segment *viewerProjectileSegment,
	tempEntities []event.TempEntity,
	maxAttachSeconds float64,
	maxAttachDistance float64,
) {
	if segment == nil || segment.Weapon != "GL" {
		return
	}

	bestIndex := -1
	bestTimeDelta := math.MaxFloat64
	for index, tempEntity := range tempEntities {
		if tempEntity.Kind != protocol.TEExplosion &&
			tempEntity.Kind != protocol.TETarExplosion {
			continue
		}

		timeDelta := tempEntity.Time - segment.EndTime
		if timeDelta < 0 || timeDelta > maxAttachSeconds {
			continue
		}

		distance := math.Hypot(
			float64(tempEntity.Pos.X)-segment.EndX,
			float64(tempEntity.Pos.Y)-segment.EndY,
		)
		if distance > maxAttachDistance {
			continue
		}

		if timeDelta < bestTimeDelta {
			bestTimeDelta = timeDelta
			bestIndex = index
		}
	}

	if bestIndex < 0 {
		return
	}

	explosion := tempEntities[bestIndex]
	segment.EndTime = explosion.Time
	segment.EndX = float64(explosion.Pos.X)
	segment.EndY = float64(explosion.Pos.Y)
}

func buildViewerTempEntities(
	tempEntities []event.TempEntity,
	clipStart, clipEnd float64,
) []viewerTempEntity {
	out := make([]viewerTempEntity, 0, len(tempEntities))
	for _, tempEntity := range tempEntities {
		if tempEntity.Time < clipStart || tempEntity.Time > clipEnd {
			continue
		}
		out = append(out, viewerTempEntity{
			Time:  tempEntity.Time,
			Kind:  tempEntity.Kind,
			X:     float64(tempEntity.Pos.X),
			Y:     float64(tempEntity.Pos.Y),
			EndX:  float64(tempEntity.EndPos.X),
			EndY:  float64(tempEntity.EndPos.Y),
			Count: tempEntity.Count,
		})
	}
	return out
}

func buildViewerSamplesByPlayer(
	samplesByPlayer map[string][]model.FrameSample,
) map[string][]viewerSample {
	out := make(map[string][]viewerSample, len(samplesByPlayer))
	for player, samples := range samplesByPlayer {
		viewerSamples := make([]viewerSample, 0, len(samples))
		for _, sample := range samples {
			viewerSamples = append(viewerSamples, viewerSample{
				Time:   sample.Time,
				X:      sample.X,
				Y:      sample.Y,
				Yaw:    sample.Yaw,
				Frags:  sample.Frags,
				Health: sample.Health,
				Armor:  sample.Armor,
				Flags:  sampleFlags(sample),
			})
		}
		out[player] = viewerSamples
	}
	return out
}

func sampleFlags(sample model.FrameSample) int {
	flags := 0
	if sample.HasSG {
		flags |= flagSG
	}
	if sample.HasNG {
		flags |= flagNG
	}
	if sample.HasSSG {
		flags |= flagSSG
	}
	if sample.HasSNG {
		flags |= flagSNG
	}
	if sample.HasGL {
		flags |= flagGL
	}
	if sample.HasRL {
		flags |= flagRL
	}
	if sample.HasLG {
		flags |= flagLG
	}
	if sample.HasQuad {
		flags |= flagQuad
	}
	if sample.HasRing {
		flags |= flagRing
	}
	if sample.HasPent {
		flags |= flagPent
	}
	return flags
}

func worldToViewerPixel(
	x, y float64,
	bounds model.RenderBounds,
	width, height int,
	rotate bool,
) (int, int) {
	spanX := math.Max(bounds.MaxX-bounds.MinX, 1)
	spanY := math.Max(bounds.MaxY-bounds.MinY, 1)
	nx := (x - bounds.MinX) / spanX
	ny := (y - bounds.MinY) / spanY
	px := nx * float64(width-1)
	py := (1.0 - ny) * float64(height-1)
	if rotate {
		px = ny * float64(width-1)
		py = nx * float64(height-1)
	}
	return int(math.Round(px)), int(math.Round(py))
}

func polygonPixelArea(points []image.Point) float64 {
	area := 0.0
	for i := range points {
		j := (i + 1) % len(points)
		area += float64(
			points[i].X*points[j].Y - points[j].X*points[i].Y,
		)
	}
	return math.Abs(area) * 0.5
}
