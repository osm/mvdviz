package html

import (
	_ "embed"

	"github.com/osm/quake/common/bsp"
	"github.com/osm/quake/demo/mvd/event"

	"github.com/osm/mvdviz/internal/model"
)

type ViewerConfig struct {
	Samples           []model.FrameSample
	ProjectileSamples []model.ProjectileSample
	KTX               []event.KTXEvent
	Damages           []event.Damage
	Frags             []event.Frag
	Shots             []event.Shot
	TempEntities      []event.TempEntity
	ItemTimers        map[int][]model.ItemTimerState
	MapName           string
	OutputPath        string
	BSP               *bsp.BSP
	EntityBaseOffset  int
	MaxSize           int
	PlaybackSpeed     float64
	StartSeconds      float64
	EndSeconds        float64
}

const (
	flagSG = 1 << iota
	flagNG
	flagSSG
	flagSNG
	flagGL
	flagRL
	flagLG
	flagQuad
	flagRing
	flagPent
)

const (
	reservedHeaderHeight     = 0
	minPolygonArea           = 6.0
	horizontalPlaneTolerance = 8.0
	defaultSurfaceShade      = 52
	autoRotateAspectRatio    = 1.1
)

var defaultTeamPalette = [...]string{
	"rgb(102,214,114)",
	"rgb(255,118,163)",
	"rgb(96,185,255)",
	"rgb(255,212,74)",
}

type viewerDocument struct {
	MapName            string                       `json:"m"`
	Width              int                          `json:"w"`
	Height             int                          `json:"h"`
	HeaderHeight       int                          `json:"hh"`
	Rotate             bool                         `json:"ro"`
	ClipStart          float64                      `json:"cs"`
	ClipEnd            float64                      `json:"ce"`
	PlaybackSpeed      float64                      `json:"ps"`
	Bounds             viewerBounds                 `json:"b"`
	Polygons           []viewerPolygon              `json:"p"`
	Items              []viewerItem                 `json:"i"`
	ItemTimers         map[string][]viewerItemTimer `json:"t"`
	Backpacks          []viewerBackpack             `json:"bp"`
	Damages            []viewerDamage               `json:"da"`
	Deaths             []viewerDeath                `json:"de"`
	ProjectileSegments []viewerProjectileSegment    `json:"pr"`
	TempEntities       []viewerTempEntity           `json:"te"`
	Samples            map[string][]viewerSample    `json:"s"`
	Players            []string                     `json:"pl"`
	PlayerTeams        map[string]string            `json:"pt"`
	TeamColors         map[string]string            `json:"tc"`
}

type viewerBounds struct {
	MinX float64 `json:"x0"`
	MinY float64 `json:"y0"`
	MaxX float64 `json:"x1"`
	MaxY float64 `json:"y1"`
}

type viewerPolygon struct {
	Verts [][2]float64 `json:"v"`
	Color [3]uint8     `json:"c"`
}

type viewerItem struct {
	Entity      int     `json:"e"`
	X           float64 `json:"x"`
	Y           float64 `json:"y"`
	Z           float64 `json:"z"`
	Code        string  `json:"c"`
	RespawnTime int     `json:"r"`
}

type viewerItemTimer struct {
	Time      float64 `json:"t"`
	End       float64 `json:"e"`
	ShowTimer bool    `json:"s"`
}

type viewerBackpack struct {
	Start  float64 `json:"s"`
	Hide   float64 `json:"h"`
	End    float64 `json:"e"`
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Weapon string  `json:"w"`
	Player string  `json:"p"`
}

type viewerDamage struct {
	Time   float64 `json:"t"`
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Amount int     `json:"d"`
}

type viewerDeath struct {
	Time   float64 `json:"t"`
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Weapon string  `json:"w"`
}

type viewerProjectileSegment struct {
	StartTime float64 `json:"t"`
	EndTime   float64 `json:"e"`
	X         float64 `json:"x"`
	Y         float64 `json:"y"`
	EndX      float64 `json:"x2"`
	EndY      float64 `json:"y2"`
	Weapon    string  `json:"w"`
}

type viewerTempEntity struct {
	Time  float64 `json:"t"`
	Kind  byte    `json:"k"`
	X     float64 `json:"x"`
	Y     float64 `json:"y"`
	EndX  float64 `json:"x2"`
	EndY  float64 `json:"y2"`
	Count byte    `json:"c"`
}

type viewerSample struct {
	Time   float64 `json:"t"`
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Yaw    float64 `json:"y0"`
	Frags  int     `json:"f"`
	Health int     `json:"h"`
	Armor  int     `json:"a"`
	Flags  int     `json:"g"`
}

//go:embed index.html
var viewerTemplateSource string
