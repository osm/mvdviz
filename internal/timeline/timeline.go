package timeline

import (
	"sort"

	"github.com/osm/mvdviz/internal/model"
)

func sampleAtOrBefore(
	samples []model.FrameSample,
	time float64,
) (model.FrameSample, bool) {
	if len(samples) == 0 {
		return model.FrameSample{}, false
	}
	idx := sort.Search(len(samples), func(i int) bool {
		return samples[i].Time > time
	}) - 1
	if idx < 0 {
		return model.FrameSample{}, false
	}
	return samples[idx], true
}
