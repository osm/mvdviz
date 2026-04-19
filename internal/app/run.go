package app

import (
	"fmt"

	"github.com/osm/quake/demo/mvd/event"

	"github.com/osm/mvdviz/internal/bspview"
	"github.com/osm/mvdviz/internal/model"
	"github.com/osm/mvdviz/internal/render/html"
	"github.com/osm/mvdviz/internal/timeline"
)

func Run(cfg Config) error {
	demoData, err := readDemoFile(cfg.demoPath)
	if err != nil {
		return fmt.Errorf("read demo: %w", err)
	}

	demoResult, err := event.Parse(demoData)
	if err != nil {
		return fmt.Errorf("parse demo: %w", err)
	}
	if len(demoResult.Players()) == 0 {
		return fmt.Errorf("found no players in demo")
	}

	worldBSP, err := resolveBSP(cfg.bspPath, cfg.quakeDir, demoResult)
	if err != nil {
		return fmt.Errorf("resolve bsp: %w", err)
	}
	if worldBSP == nil {
		return missingBSPError(demoResult.MapName())
	}

	playerStates := timeline.PlayerStates(demoResult.Events)
	projectileSamples := timeline.ProjectileSamples(demoResult.Events)
	ktxEvents := timeline.KTXEvents(demoResult.Events)
	damages := timeline.Damages(demoResult.Events)
	frags := timeline.Frags(demoResult.Events)
	shots := timeline.Shots(demoResult.Events)
	tempEntities := timeline.TempEntities(demoResult.Events)
	if len(ktxEvents) == 0 {
		playerStates = timeline.AssignLegacyDemoTimes(playerStates, demoData)
	}
	playerStates = timeline.DownsamplePlayerStates(
		playerStates,
		float64(cfg.sampleMS)/1000.0,
	)
	if len(playerStates) == 0 {
		return fmt.Errorf("found no player samples in demo")
	}

	frameSamples := timeline.PlayerStatesToFrameSamples(playerStates)
	mapItems := bspview.LoadItemsFromBSP(
		worldBSP,
		demoResult.EntityBaseOffset(),
	)

	var itemTimers map[int][]model.ItemTimerState
	if len(ktxEvents) > 0 {
		itemTimers = timeline.BuildItemTimers(
			ktxEvents,
			timeline.GroupSamplesByPlayer(frameSamples),
			mapItems,
		)
	} else {
		itemTimers = timeline.BuildInferredItemTimers(frameSamples, mapItems)
	}

	viewerConfig := html.ViewerConfig{
		Samples:           frameSamples,
		ProjectileSamples: projectileSamples,
		KTX:               ktxEvents,
		Damages:           damages,
		Frags:             frags,
		Shots:             shots,
		TempEntities:      tempEntities,
		ItemTimers:        itemTimers,
		MapName:           demoResult.MapName(),
		OutputPath:        cfg.outputPath,
		BSP:               worldBSP,
		EntityBaseOffset:  demoResult.EntityBaseOffset(),
		MaxSize:           cfg.maxSize,
		PlaybackSpeed:     cfg.playbackSpeed,
		StartSeconds:      cfg.startSeconds,
		EndSeconds:        cfg.endSeconds,
	}

	if err := html.WriteViewer(viewerConfig); err != nil {
		return fmt.Errorf("write html viewer: %w", err)
	}

	fmt.Printf("wrote %s\n", cfg.outputPath)
	return nil
}
