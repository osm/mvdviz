package html

import (
	"fmt"
	"sort"
	"strings"

	"github.com/osm/mvdviz/internal/model"
	"github.com/osm/mvdviz/internal/timeline"
)

func buildViewerTitle(mapName string, samples []model.FrameSample) string {
	mapName = strings.TrimSpace(mapName)
	if len(samples) == 0 {
		return formatViewerTitle("", mapName)
	}

	samplesByPlayer := timeline.GroupSamplesByPlayer(samples)
	players := sortedPlayers(samplesByPlayer)
	playerTeams := buildPlayerTeams(samplesByPlayer)

	teamNames := uniqueNonEmptyTeamNames(players, playerTeams)
	switch {
	case len(players) == 2 && len(teamNames) <= 1:
		return formatViewerTitle(strings.Join(players, " vs "), mapName)
	case len(teamNames) == 2:
		return formatViewerTitle(teamNames[0]+" vs "+teamNames[1], mapName)
	case len(teamNames) == 1:
		return formatViewerTitle(teamNames[0], mapName)
	case len(players) > 0 && mapName != "":
		return formatViewerTitle(fmt.Sprintf("%d players", len(players)), mapName)
	default:
		return formatViewerTitle("", mapName)
	}
}

func uniqueNonEmptyTeamNames(
	players []string,
	playerTeams map[string]string,
) []string {
	var teamNames []string
	seen := make(map[string]bool)
	for _, player := range players {
		teamName := strings.TrimSpace(playerTeams[player])
		if teamName == "" || seen[strings.ToLower(teamName)] {
			continue
		}
		seen[strings.ToLower(teamName)] = true
		teamNames = append(teamNames, teamName)
	}
	return teamNames
}

func formatViewerTitle(subject, mapName string) string {
	subject = strings.TrimSpace(subject)
	mapName = strings.TrimSpace(mapName)
	switch {
	case subject != "" && mapName != "":
		return "mvdviz - " + subject + " - " + mapName
	case subject != "":
		return "mvdviz - " + subject
	case mapName != "":
		return "mvdviz - " + mapName
	default:
		return "mvdviz viewer"
	}
}

func sortedPlayers(samplesByPlayer map[string][]model.FrameSample) []string {
	players := make([]string, 0, len(samplesByPlayer))
	for player := range samplesByPlayer {
		players = append(players, player)
	}
	sort.Slice(players, func(i, j int) bool {
		return strings.ToLower(players[i]) < strings.ToLower(players[j])
	})
	return players
}
