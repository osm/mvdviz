package app

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/osm/quake/common/bsp"
	"github.com/osm/quake/common/pak"
	"github.com/osm/quake/demo/mvd/event"

	"github.com/osm/mvdviz/internal/bspview"
)

const (
	id1DirName    = "id1"
	qwDirName     = "qw"
	mapsDirName   = "maps"
	pakSearchGlob = "pak*.pak"
)

func resolveBSP(
	configuredPath string,
	quakeDir string,
	demoResult *event.Result,
) (*bsp.BSP, error) {
	if strings.TrimSpace(configuredPath) != "" {
		return bspview.ParseFile(configuredPath)
	}

	mapName := strings.TrimSpace(demoResult.MapName())
	if mapName == "" {
		return nil, nil
	}

	loosePath, err := findLooseBSP(quakeDir, mapName)
	if err != nil {
		return nil, err
	}
	if loosePath != "" {
		return bspview.ParseFile(loosePath)
	}

	bspData, err := findBSPInPak(quakeDir, mapName)
	if err != nil {
		return nil, err
	}
	if len(bspData) == 0 {
		return nil, nil
	}

	return bsp.Parse(bspData)
}

func findLooseBSP(quakeDir, mapName string) (string, error) {
	targetName := mapName + ".bsp"

	for _, root := range searchRoots(quakeDir) {
		candidates := []string{
			filepath.Join(root, targetName),
			filepath.Join(root, mapsDirName, targetName),
			filepath.Join(root, id1DirName, mapsDirName, targetName),
			filepath.Join(root, qwDirName, mapsDirName, targetName),
		}

		for _, candidate := range candidates {
			info, err := os.Stat(candidate)
			if err == nil && !info.IsDir() {
				return candidate, nil
			}
			if err != nil && !os.IsNotExist(err) {
				return "", err
			}
		}
	}

	return "", nil
}

func findBSPInPak(quakeDir, mapName string) ([]byte, error) {
	targetPath := filepath.ToSlash(
		filepath.Join(mapsDirName, mapName+".bsp"),
	)

	for _, root := range searchRoots(quakeDir) {
		pakPaths, err := filepath.Glob(
			filepath.Join(root, id1DirName, pakSearchGlob),
		)
		if err != nil {
			return nil, err
		}
		sort.Strings(pakPaths)

		for _, pakPath := range pakPaths {
			data, err := os.ReadFile(pakPath)
			if err != nil {
				return nil, err
			}

			pakFile, err := pak.Parse(data)
			if err != nil {
				return nil, err
			}

			for _, file := range pakFile.Files {
				if !strings.EqualFold(file.Path, targetPath) {
					continue
				}
				return file.Data, nil
			}
		}
	}

	return nil, nil
}

func searchRoots(quakeDir string) []string {
	var roots []string
	seen := make(map[string]bool)

	addRoot := func(root string) {
		root = strings.TrimSpace(root)
		if root == "" {
			return
		}
		cleanRoot := filepath.Clean(root)
		if seen[cleanRoot] {
			return
		}
		seen[cleanRoot] = true
		roots = append(roots, cleanRoot)
	}

	if strings.TrimSpace(quakeDir) != "" {
		addRoot(quakeDir)
	}

	return roots
}

func missingBSPError(mapName string) error {
	if strings.TrimSpace(mapName) == "" {
		return fmt.Errorf(
			"no -bsp given and demo did not expose a map name for auto lookup",
		)
	}

	return fmt.Errorf(
		"could not find %s.bsp or an id1/%s entry in local pak files",
		mapName,
		filepath.ToSlash(filepath.Join(mapsDirName, mapName+".bsp")),
	)
}
