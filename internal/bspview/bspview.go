package bspview

import (
	"encoding/binary"
	"fmt"
	"math"
	"os"

	"github.com/osm/quake/common/bsp"
	"github.com/osm/quake/common/item"
	"github.com/osm/quake/common/palette"

	"github.com/osm/mvdviz/internal/model"
)

const mapBoundsPadding = 128
const texSpecialFlag = 0x1

func DeriveBoundsFromSamples(
	samples []model.FrameSample,
	world *bsp.BSP,
) (model.RenderBounds, error) {
	if world != nil {
		return LoadBoundsFromBSP(world)
	}
	if len(samples) == 0 {
		return model.RenderBounds{}, fmt.Errorf("no points available for bounds")
	}

	minX, maxX := samples[0].X, samples[0].X
	minY, maxY := samples[0].Y, samples[0].Y

	for _, sample := range samples[1:] {
		if sample.X < minX {
			minX = sample.X
		}
		if sample.X > maxX {
			maxX = sample.X
		}
		if sample.Y < minY {
			minY = sample.Y
		}
		if sample.Y > maxY {
			maxY = sample.Y
		}
	}

	return model.RenderBounds{
		MinX: minX - mapBoundsPadding,
		MinY: minY - mapBoundsPadding,
		MaxX: maxX + mapBoundsPadding,
		MaxY: maxY + mapBoundsPadding,
	}, nil
}

func LoadBoundsFromBSP(world *bsp.BSP) (model.RenderBounds, error) {
	faces := LoadRenderableFacesFromBSP(world)
	if len(faces) > 0 {
		first := true
		var minX, minY, maxX, maxY float64

		for _, face := range faces {
			for _, vertex := range face.Verts {
				x := float64(vertex.X)
				y := float64(vertex.Y)

				if first {
					minX, maxX = x, x
					minY, maxY = y, y
					first = false
					continue
				}

				if x < minX {
					minX = x
				}
				if x > maxX {
					maxX = x
				}
				if y < minY {
					minY = y
				}
				if y > maxY {
					maxY = y
				}
			}
		}

		if !first {
			return model.RenderBounds{
				MinX: minX - mapBoundsPadding,
				MinY: minY - mapBoundsPadding,
				MaxX: maxX + mapBoundsPadding,
				MaxY: maxY + mapBoundsPadding,
			}, nil
		}
	}

	return readModelBounds(world)
}

func LoadRenderableFacesFromBSP(world *bsp.BSP) []model.BSPFace {
	faces := make([]model.BSPFace, 0, len(world.Faces))

	for _, face := range world.Faces {
		texinfoIndex := int(face.Texinfo)
		if texinfoIndex < 0 || texinfoIndex >= len(world.Texinfo) {
			continue
		}

		firstEdge := int(face.FirstEdge)
		verts := make([]model.Vec3, 0, int(face.NumEdges))
		for edgeIndex := 0; edgeIndex < int(face.NumEdges); edgeIndex++ {
			surfedgeIndex := world.Surfedges[firstEdge+edgeIndex]
			var vertexIndex uint16
			if surfedgeIndex >= 0 {
				vertexIndex = world.Edges[surfedgeIndex].A
			} else {
				vertexIndex = world.Edges[-surfedgeIndex].B
			}
			if int(vertexIndex) >= len(world.Vertices) {
				continue
			}

			vertex := world.Vertices[vertexIndex]
			verts = append(verts, model.Vec3{
				X: vertex.X,
				Y: vertex.Y,
				Z: vertex.Z,
			})
		}

		if len(verts) < 3 {
			continue
		}

		faces = append(faces, model.BSPFace{
			Verts:        verts,
			Special:      world.Texinfo[texinfoIndex].Flags&texSpecialFlag != 0,
			TextureIndex: int(world.Texinfo[texinfoIndex].Miptex),
		})
	}

	return faces
}

func LoadTextureColorsFromBSP(world *bsp.BSP) map[int]model.RGB {
	textureColors := make(map[int]model.RGB)
	if len(world.Miptex) < 4 {
		return textureColors
	}

	textureCount := int(binary.LittleEndian.Uint32(world.Miptex[:4]))
	offsetTableEnd := 4 + textureCount*4
	if textureCount <= 0 || len(world.Miptex) < offsetTableEnd {
		return textureColors
	}

	for textureIndex := 0; textureIndex < textureCount; textureIndex++ {
		offsetStart := 4 + textureIndex*4
		textureOffset := int(
			binary.LittleEndian.Uint32(world.Miptex[offsetStart : offsetStart+4]),
		)
		if textureOffset <= 0 || textureOffset+40 > len(world.Miptex) {
			continue
		}

		width := int(binary.LittleEndian.Uint32(world.Miptex[textureOffset+16:]))
		height := int(binary.LittleEndian.Uint32(world.Miptex[textureOffset+20:]))
		pixelsOffset := int(
			binary.LittleEndian.Uint32(world.Miptex[textureOffset+24:]),
		)
		if width <= 0 || height <= 0 || pixelsOffset <= 0 {
			continue
		}

		pixelStart := textureOffset + pixelsOffset
		pixelEnd := pixelStart + width*height
		if pixelStart < 0 || pixelEnd > len(world.Miptex) {
			continue
		}

		textureColors[textureIndex] = averageTextureColor(
			world.Miptex[pixelStart:pixelEnd],
		)
	}

	return textureColors
}

func LoadItemsFromBSP(world *bsp.BSP, entityBaseOffset int) []model.MapItem {
	var items []model.MapItem
	for _, entity := range world.Entities {
		mapPickup, ok := item.FromBSPEntity(entity)
		if !ok {
			continue
		}

		items = append(items, model.MapItem{
			Entity:      entity.Index + entityBaseOffset,
			X:           entity.Origin[0],
			Y:           entity.Origin[1],
			Z:           entity.Origin[2],
			Code:        mapPickup.Short,
			RespawnTime: mapPickup.RespawnTime,
		})
	}

	return dedupeMapItems(items)
}

func CanvasSize(bounds model.RenderBounds, maxSize int) (int, int) {
	spanX := math.Max(bounds.MaxX-bounds.MinX, 1)
	spanY := math.Max(bounds.MaxY-bounds.MinY, 1)

	if spanX >= spanY {
		return maxSize, int(math.Max(1, math.Round(float64(maxSize)*spanY/spanX)))
	}

	return int(math.Max(1, math.Round(float64(maxSize)*spanX/spanY))), maxSize
}

func readModelBounds(world *bsp.BSP) (model.RenderBounds, error) {
	if len(world.Models) == 0 {
		return model.RenderBounds{}, fmt.Errorf("bsp has no models")
	}

	bounds := world.Models[0].Bounds
	return model.RenderBounds{
		MinX: float64(bounds.Min[0]) - mapBoundsPadding,
		MinY: float64(bounds.Min[1]) - mapBoundsPadding,
		MaxX: float64(bounds.Max[0]) + mapBoundsPadding,
		MaxY: float64(bounds.Max[1]) + mapBoundsPadding,
	}, nil
}

func ParseFile(path string) (*bsp.BSP, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	return bsp.Parse(data)
}

func averageTextureColor(pixels []byte) model.RGB {
	var sumR, sumG, sumB uint64
	var count uint64

	for _, paletteIndex := range pixels {
		if paletteIndex == 255 {
			continue
		}

		color := palette.Palette[paletteIndex]
		sumR += uint64(color.R)
		sumG += uint64(color.G)
		sumB += uint64(color.B)
		count++
	}

	if count == 0 {
		return model.RGB{R: 96, G: 104, B: 112}
	}

	return model.RGB{
		R: uint8(sumR / count),
		G: uint8(sumG / count),
		B: uint8(sumB / count),
	}
}

func dedupeMapItems(items []model.MapItem) []model.MapItem {
	seen := make(map[string]bool)
	out := make([]model.MapItem, 0, len(items))

	for _, item := range items {
		key := fmt.Sprintf(
			"%d:%s:%.0f:%.0f:%.0f",
			item.Entity,
			item.Code,
			item.X,
			item.Y,
			item.Z,
		)
		if seen[key] {
			continue
		}

		seen[key] = true
		out = append(out, item)
	}

	return out
}
