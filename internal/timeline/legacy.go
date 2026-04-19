package timeline

import (
	"strings"

	"github.com/osm/quake/common/args"
	"github.com/osm/quake/common/ascii"
	"github.com/osm/quake/common/context"
	"github.com/osm/quake/common/infostring"
	"github.com/osm/quake/demo/mvd"
	"github.com/osm/quake/demo/mvd/event"
	"github.com/osm/quake/packet/command/stufftext"
	"github.com/osm/quake/packet/svc"
)

const legacyCountdownSeconds = 20.0

func AssignLegacyDemoTimes(
	states []event.PlayerState,
	demoData []byte,
) []event.PlayerState {
	if len(states) == 0 || playerStateTimesVary(states) {
		return states
	}

	normalized := make([]event.PlayerState, len(states))
	copy(normalized, states)

	frameIndexes, frameCount := inferLegacyFrameIndexes(normalized)
	demoDuration := legacyDemoDuration(demoData)
	if demoDuration <= 0 || frameCount <= 1 {
		return states
	}

	frameStep := demoDuration / float64(frameCount-1)
	pregameOffset := legacyPregameOffset(demoData)

	out := normalized[:0]
	for i := range normalized {
		normalized[i].Time = float64(frameIndexes[i])*frameStep - pregameOffset
		if normalized[i].Time < 0 {
			continue
		}
		out = append(out, normalized[i])
	}

	if len(out) == 0 {
		return normalized
	}
	return out
}

func legacyDemoDuration(demoData []byte) float64 {
	if len(demoData) == 0 {
		return 0
	}

	demoFile, err := mvd.Parse(context.New(), demoData)
	if err != nil {
		return 0
	}

	var duration float64
	for _, packetData := range demoFile.Data {
		duration += float64(packetData.Timestamp) * 0.001
	}

	return duration
}

func legacyPregameOffset(demoData []byte) float64 {
	if len(demoData) == 0 {
		return 0
	}

	demoFile, err := mvd.Parse(context.New(), demoData)
	if err != nil {
		return 0
	}

	for _, packetData := range demoFile.Data {
		if packetData.Read == nil {
			continue
		}

		gameData, ok := packetData.Read.Packet.(*svc.GameData)
		if !ok {
			continue
		}

		for _, command := range gameData.Commands {
			stuffText, ok := command.(*stufftext.Command)
			if !ok {
				continue
			}
			if hasLegacyCountdownStatus(stuffText) {
				return legacyCountdownSeconds
			}
		}
	}

	return 0
}

func hasLegacyCountdownStatus(cmd *stufftext.Command) bool {
	if cmd == nil {
		return false
	}

	for _, command := range args.Parse(cmd.String) {
		if command.Cmd != "fullserverinfo" || len(command.Args) == 0 {
			continue
		}

		info := infostring.Parse(command.Args[0])
		status := strings.TrimSpace(ascii.Parse(info.Get("status")))
		if strings.EqualFold(status, "Countdown") {
			return true
		}
	}

	return false
}
