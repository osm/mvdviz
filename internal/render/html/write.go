package html

import (
	"bytes"
	"compress/gzip"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html/template"
	"os"
	"strconv"

	"github.com/osm/mvdviz/internal/timeline"
)

var viewerTemplate = template.Must(
	template.New("viewer").Parse(viewerTemplateSource),
)

type viewerTemplateData struct {
	Title  string
	Width  int
	Height int
	Data   template.JS
}

func WriteViewer(cfg ViewerConfig) error {
	clipSamples := timeline.ClipSamplesToTimeRange(
		cfg.Samples,
		cfg.StartSeconds,
		cfg.EndSeconds,
	)
	if len(clipSamples) == 0 {
		return fmt.Errorf("no player samples in requested time range")
	}

	document, err := buildViewerDocument(cfg, clipSamples)
	if err != nil {
		return err
	}
	sanitizeViewerDocument(&document)

	jsonData, err := json.Marshal(document)
	if err != nil {
		return err
	}
	compressedData, err := gzipBase64(jsonData)
	if err != nil {
		return err
	}

	var page bytes.Buffer
	viewerTitle := buildViewerTitle(cfg.MapName, clipSamples)
	if err := viewerTemplate.Execute(&page, viewerTemplateData{
		Title:  viewerTitle,
		Width:  document.Width,
		Height: document.Height,
		Data:   template.JS(strconv.Quote(compressedData)),
	}); err != nil {
		return err
	}

	return os.WriteFile(cfg.OutputPath, page.Bytes(), 0o644)
}

func gzipBase64(data []byte) (string, error) {
	var buf bytes.Buffer
	writer := gzip.NewWriter(&buf)
	if _, err := writer.Write(data); err != nil {
		return "", err
	}
	if err := writer.Close(); err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(buf.Bytes()), nil
}
