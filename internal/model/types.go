package model

const BackpackLifetimeSeconds = 120

type RenderBounds struct {
	MinX float64
	MinY float64
	MaxX float64
	MaxY float64
}

type MapItem struct {
	Entity      int
	X           float64
	Y           float64
	Z           float64
	Code        string
	RespawnTime int
}

type RGB struct {
	R uint8
	G uint8
	B uint8
}

type BSPFace struct {
	Verts        []Vec3
	Special      bool
	TextureIndex int
}

type FrameSample struct {
	Time    float64
	Edict   int
	Player  string
	Team    string
	X       float64
	Y       float64
	Z       float64
	Yaw     float64
	Frags   int
	Health  int
	Armor   int
	HasSG   bool
	HasNG   bool
	HasSSG  bool
	HasSNG  bool
	HasGL   bool
	HasRL   bool
	HasLG   bool
	HasQuad bool
	HasRing bool
	HasPent bool
}

type ProjectileSample struct {
	Time   float64
	Entity int
	Weapon string
	X      float64
	Y      float64
	Z      float64
}

type ItemTimerState struct {
	Time      float64
	Entity    int
	End       float64
	ShowTimer bool
}

type BackpackState struct {
	Entity int
	Start  float64
	End    float64
	X      float64
	Y      float64
	Weapon string
	Player string
}
