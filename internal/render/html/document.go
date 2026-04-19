package html

import (
	"math"
	"sort"
	"strings"

	"github.com/osm/mvdviz/internal/bspview"
	"github.com/osm/mvdviz/internal/model"
	"github.com/osm/mvdviz/internal/timeline"
)

func buildViewerDocument(
	cfg ViewerConfig,
	clipSamples []model.FrameSample,
) (viewerDocument, error) {
	bounds, err := bspview.DeriveBoundsFromSamples(clipSamples, cfg.BSP)
	if err != nil {
		return viewerDocument{}, err
	}

	items := bspview.LoadItemsFromBSP(cfg.BSP, cfg.EntityBaseOffset)
	textureColors := bspview.LoadTextureColorsFromBSP(cfg.BSP)
	layout := buildViewerLayout(bounds, cfg.MaxSize)
	sampleSets := buildViewerSampleSets(cfg.Samples, clipSamples)

	document := viewerDocument{
		MapName:       cfg.MapName,
		Width:         layout.Width,
		Height:        layout.MapHeight + reservedHeaderHeight,
		HeaderHeight:  reservedHeaderHeight,
		Rotate:        layout.Rotate,
		ClipStart:     clipSamples[0].Time,
		ClipEnd:       clipSamples[len(clipSamples)-1].Time,
		PlaybackSpeed: cfg.PlaybackSpeed,
		Bounds:        buildViewerBounds(bounds),
		Polygons: buildViewerPolygons(
			bspview.LoadRenderableFacesFromBSP(cfg.BSP),
			textureColors,
			bounds,
			layout.Width,
			layout.MapHeight,
			layout.Rotate,
		),
		Items:      buildViewerItems(items),
		ItemTimers: buildViewerItemTimers(itemTimersForViewer(cfg, sampleSets.AllByPlayer, items)),
		Backpacks: buildViewerBackpacks(
			timeline.BuildBackpackTimeline(cfg.KTX, sampleSets.AllByPlayer),
		),
		Damages: buildViewerDamages(
			cfg.Damages,
			clipSamples[0].Time,
			clipSamples[len(clipSamples)-1].Time,
		),
		Deaths: buildViewerDeaths(
			cfg.Frags,
			clipSamples[0].Time,
			clipSamples[len(clipSamples)-1].Time,
		),
		ProjectileSegments: buildProjectileSegments(
			cfg.ProjectileSamples,
			cfg.Shots,
			cfg.TempEntities,
			clipSamples[0].Time,
			clipSamples[len(clipSamples)-1].Time,
		),
		TempEntities: buildViewerTempEntities(
			cfg.TempEntities,
			clipSamples[0].Time,
			clipSamples[len(clipSamples)-1].Time,
		),
		Samples:     buildViewerSamplesByPlayer(sampleSets.ClipByPlayer),
		Players:     sortedPlayers(sampleSets.ClipByPlayer),
		PlayerTeams: buildPlayerTeams(sampleSets.ClipByPlayer),
		TeamColors:  buildTeamColors(clipSamples),
	}

	return document, nil
}

type viewerLayout struct {
	Width     int
	MapHeight int
	Rotate    bool
}

type viewerSampleSets struct {
	AllByPlayer  map[string][]model.FrameSample
	ClipByPlayer map[string][]model.FrameSample
}

func buildViewerLayout(bounds model.RenderBounds, maxSize int) viewerLayout {
	rotate := shouldRotate(bounds)
	width, mapHeight := bspview.CanvasSize(bounds, maxSize)
	if rotate {
		width, mapHeight = mapHeight, width
	}

	return viewerLayout{
		Width:     width,
		MapHeight: mapHeight,
		Rotate:    rotate,
	}
}

func buildViewerSampleSets(
	allSamples []model.FrameSample,
	clipSamples []model.FrameSample,
) viewerSampleSets {
	return viewerSampleSets{
		AllByPlayer:  timeline.GroupSamplesByPlayer(allSamples),
		ClipByPlayer: timeline.GroupSamplesByPlayer(clipSamples),
	}
}

func buildViewerBounds(bounds model.RenderBounds) viewerBounds {
	return viewerBounds{
		MinX: bounds.MinX,
		MinY: bounds.MinY,
		MaxX: bounds.MaxX,
		MaxY: bounds.MaxY,
	}
}

func itemTimersForViewer(
	cfg ViewerConfig,
	samplesByPlayer map[string][]model.FrameSample,
	items []model.MapItem,
) map[int][]model.ItemTimerState {
	if len(cfg.ItemTimers) > 0 {
		return cfg.ItemTimers
	}
	return timeline.BuildItemTimers(cfg.KTX, samplesByPlayer, items)
}

func buildPlayerTeams(
	samplesByPlayer map[string][]model.FrameSample,
) map[string]string {
	out := make(map[string]string, len(samplesByPlayer))
	for player, samples := range samplesByPlayer {
		team := ""
		for _, sample := range samples {
			team = strings.TrimSpace(sample.Team)
			if team != "" {
				break
			}
		}
		out[player] = team
	}
	return out
}

func shouldRotate(bounds model.RenderBounds) bool {
	spanX := math.Max(bounds.MaxX-bounds.MinX, 1)
	spanY := math.Max(bounds.MaxY-bounds.MinY, 1)
	return spanY/spanX > autoRotateAspectRatio
}

func buildTeamColors(samples []model.FrameSample) map[string]string {
	players := make([]string, 0)
	seenPlayers := make(map[string]bool)
	teams := make([]string, 0)
	seenTeams := make(map[string]bool)
	for _, sample := range samples {
		if !seenPlayers[sample.Player] {
			seenPlayers[sample.Player] = true
			players = append(players, sample.Player)
		}
		team := strings.TrimSpace(sample.Team)
		if team == "" {
			team = sample.Player
		}
		if seenTeams[team] {
			continue
		}
		seenTeams[team] = true
		teams = append(teams, team)
	}

	if len(players) == 2 && len(teams) == 1 {
		sort.Strings(players)
		return map[string]string{
			players[0]: defaultTeamPalette[0],
			players[1]: defaultTeamPalette[1],
			teams[0]:   defaultTeamPalette[0],
		}
	}

	out := make(map[string]string, len(teams))
	for i, team := range teams {
		out[team] = defaultTeamPalette[i%len(defaultTeamPalette)]
	}
	return out
}

func sanitizeViewerDocument(document *viewerDocument) {
	document.Bounds.MinX = finiteOrZero(document.Bounds.MinX)
	document.Bounds.MinY = finiteOrZero(document.Bounds.MinY)
	document.Bounds.MaxX = finiteOrZero(document.Bounds.MaxX)
	document.Bounds.MaxY = finiteOrZero(document.Bounds.MaxY)
	document.ClipStart = finiteOrZero(document.ClipStart)
	document.ClipEnd = finiteOrZero(document.ClipEnd)
	document.PlaybackSpeed = finiteOrZero(document.PlaybackSpeed)

	for polygonIndex := range document.Polygons {
		for vertexIndex := range document.Polygons[polygonIndex].Verts {
			document.Polygons[polygonIndex].Verts[vertexIndex][0] = finiteOrZero(
				document.Polygons[polygonIndex].Verts[vertexIndex][0],
			)
			document.Polygons[polygonIndex].Verts[vertexIndex][1] = finiteOrZero(
				document.Polygons[polygonIndex].Verts[vertexIndex][1],
			)
		}
	}

	for itemIndex := range document.Items {
		document.Items[itemIndex].X = finiteOrZero(document.Items[itemIndex].X)
		document.Items[itemIndex].Y = finiteOrZero(document.Items[itemIndex].Y)
		document.Items[itemIndex].Z = finiteOrZero(document.Items[itemIndex].Z)
	}

	for entity := range document.ItemTimers {
		for timerIndex := range document.ItemTimers[entity] {
			document.ItemTimers[entity][timerIndex].Time = finiteOrZero(
				document.ItemTimers[entity][timerIndex].Time,
			)
			document.ItemTimers[entity][timerIndex].End = finiteOrZero(
				document.ItemTimers[entity][timerIndex].End,
			)
		}
	}

	for backpackIndex := range document.Backpacks {
		document.Backpacks[backpackIndex].Start = finiteOrZero(
			document.Backpacks[backpackIndex].Start,
		)
		document.Backpacks[backpackIndex].Hide = finiteOrZero(
			document.Backpacks[backpackIndex].Hide,
		)
		document.Backpacks[backpackIndex].End = finiteOrZero(
			document.Backpacks[backpackIndex].End,
		)
		document.Backpacks[backpackIndex].X = finiteOrZero(
			document.Backpacks[backpackIndex].X,
		)
		document.Backpacks[backpackIndex].Y = finiteOrZero(
			document.Backpacks[backpackIndex].Y,
		)
	}

	for damageIndex := range document.Damages {
		document.Damages[damageIndex].Time = finiteOrZero(
			document.Damages[damageIndex].Time,
		)
		document.Damages[damageIndex].X = finiteOrZero(
			document.Damages[damageIndex].X,
		)
		document.Damages[damageIndex].Y = finiteOrZero(
			document.Damages[damageIndex].Y,
		)
	}

	for deathIndex := range document.Deaths {
		document.Deaths[deathIndex].Time = finiteOrZero(
			document.Deaths[deathIndex].Time,
		)
		document.Deaths[deathIndex].X = finiteOrZero(
			document.Deaths[deathIndex].X,
		)
		document.Deaths[deathIndex].Y = finiteOrZero(
			document.Deaths[deathIndex].Y,
		)
	}

	for segmentIndex := range document.ProjectileSegments {
		document.ProjectileSegments[segmentIndex].StartTime = finiteOrZero(
			document.ProjectileSegments[segmentIndex].StartTime,
		)
		document.ProjectileSegments[segmentIndex].EndTime = finiteOrZero(
			document.ProjectileSegments[segmentIndex].EndTime,
		)
		document.ProjectileSegments[segmentIndex].X = finiteOrZero(
			document.ProjectileSegments[segmentIndex].X,
		)
		document.ProjectileSegments[segmentIndex].Y = finiteOrZero(
			document.ProjectileSegments[segmentIndex].Y,
		)
		document.ProjectileSegments[segmentIndex].EndX = finiteOrZero(
			document.ProjectileSegments[segmentIndex].EndX,
		)
		document.ProjectileSegments[segmentIndex].EndY = finiteOrZero(
			document.ProjectileSegments[segmentIndex].EndY,
		)
	}

	for tempEntityIndex := range document.TempEntities {
		document.TempEntities[tempEntityIndex].Time = finiteOrZero(
			document.TempEntities[tempEntityIndex].Time,
		)
		document.TempEntities[tempEntityIndex].X = finiteOrZero(
			document.TempEntities[tempEntityIndex].X,
		)
		document.TempEntities[tempEntityIndex].Y = finiteOrZero(
			document.TempEntities[tempEntityIndex].Y,
		)
		document.TempEntities[tempEntityIndex].EndX = finiteOrZero(
			document.TempEntities[tempEntityIndex].EndX,
		)
		document.TempEntities[tempEntityIndex].EndY = finiteOrZero(
			document.TempEntities[tempEntityIndex].EndY,
		)
	}

	for player := range document.Samples {
		for sampleIndex := range document.Samples[player] {
			document.Samples[player][sampleIndex].Time = finiteOrZero(
				document.Samples[player][sampleIndex].Time,
			)
			document.Samples[player][sampleIndex].X = finiteOrZero(
				document.Samples[player][sampleIndex].X,
			)
			document.Samples[player][sampleIndex].Y = finiteOrZero(
				document.Samples[player][sampleIndex].Y,
			)
			document.Samples[player][sampleIndex].Yaw = finiteOrZero(
				document.Samples[player][sampleIndex].Yaw,
			)
		}
	}
}

func finiteOrZero(value float64) float64 {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return 0
	}
	return value
}
