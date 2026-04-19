package app

import (
	"flag"
	"fmt"
	"path/filepath"
	"strings"
)

type Config struct {
	demoPath      string
	bspPath       string
	quakeDir      string
	outputPath    string
	startSeconds  float64
	endSeconds    float64
	sampleMS      int
	maxSize       int
	playbackSpeed float64
}

func ParseConfig(args []string) (Config, error) {
	var cfg Config

	flags := flag.NewFlagSet("mvdviz", flag.ContinueOnError)
	flags.SetOutput(nil)

	playback := "1x"
	startTime := ""
	endTime := ""

	flags.StringVar(&cfg.demoPath, "demo", "", "path to .mvd demo")
	flags.StringVar(&cfg.bspPath, "bsp", "", "path to .bsp map file")
	flags.StringVar(
		&cfg.quakeDir,
		"quake-dir",
		"",
		"Quake root directory to search for id1/qw maps and pak files",
	)
	flags.IntVar(
		&cfg.sampleMS,
		"sample-ms",
		0,
		"player state sample interval in milliseconds, 0 keeps all samples",
	)
	flags.StringVar(
		&cfg.outputPath,
		"output",
		"",
		"path to output html file",
	)
	flags.IntVar(
		&cfg.maxSize,
		"max-size",
		1600,
		"maximum viewer map dimension in pixels",
	)
	flags.StringVar(
		&playback,
		"playback-speed",
		"1x",
		"viewer playback speed multiplier, for example 1x, 2x, 4x",
	)
	flags.StringVar(
		&startTime,
		"start-time",
		"",
		"viewer start time in MM:SS format",
	)
	flags.StringVar(
		&endTime,
		"end-time",
		"",
		"viewer end time in MM:SS format",
	)

	if err := flags.Parse(args); err != nil {
		return cfg, err
	}

	playbackSpeed, err := parsePlaybackSpeed(playback)
	if err != nil {
		return cfg, fmt.Errorf(
			"invalid -playback-speed %q: %w",
			playback,
			err,
		)
	}
	cfg.playbackSpeed = playbackSpeed

	startSeconds, endSeconds, err := parseClipRange(startTime, endTime)
	if err != nil {
		return cfg, err
	}
	cfg.startSeconds = startSeconds
	cfg.endSeconds = endSeconds

	if err := validateConfig(cfg); err != nil {
		return cfg, err
	}

	if cfg.outputPath == "" {
		cfg.outputPath = defaultOutputPath(cfg.demoPath)
	}

	return cfg, nil
}

func parseClipRange(startTime, endTime string) (float64, float64, error) {
	startSeconds := 0.0
	endSeconds := -1.0

	if strings.TrimSpace(startTime) != "" {
		value, err := parseClockTime(startTime)
		if err != nil {
			return 0, 0, fmt.Errorf(
				"invalid -start-time %q: %w",
				startTime,
				err,
			)
		}
		startSeconds = value
	}

	if strings.TrimSpace(endTime) != "" {
		value, err := parseClockTime(endTime)
		if err != nil {
			return 0, 0, fmt.Errorf(
				"invalid -end-time %q: %w",
				endTime,
				err,
			)
		}
		endSeconds = value
	}

	return startSeconds, endSeconds, nil
}

func validateConfig(cfg Config) error {
	if cfg.demoPath == "" {
		return fmt.Errorf("-demo is required")
	}
	if cfg.bspPath == "" && cfg.quakeDir == "" {
		return fmt.Errorf("either -bsp or -quake-dir is required")
	}
	if cfg.sampleMS < 0 {
		return fmt.Errorf("-sample-ms must be >= 0")
	}
	if cfg.startSeconds < 0 {
		return fmt.Errorf("-start-time must be >= 00:00")
	}
	if cfg.endSeconds >= 0 && cfg.endSeconds <= cfg.startSeconds {
		return fmt.Errorf("-end-time must be greater than -start-time")
	}
	return nil
}

func defaultOutputPath(demoPath string) string {
	base := filepath.Base(demoPath)
	if strings.HasSuffix(strings.ToLower(base), ".mvd.gz") {
		base = base[:len(base)-len(".mvd.gz")]
	} else {
		base = strings.TrimSuffix(base, filepath.Ext(base))
	}
	return filepath.Join(filepath.Dir(demoPath), base+".html")
}
