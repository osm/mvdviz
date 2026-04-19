package app

import (
	"fmt"
	"strconv"
	"strings"
)

func parsePlaybackSpeed(input string) (float64, error) {
	value := strings.TrimSpace(strings.ToLower(input))
	value = strings.TrimSuffix(value, "x")
	if value == "" {
		return 0, fmt.Errorf("must not be empty")
	}
	speed, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return 0, err
	}
	if speed <= 0 {
		return 0, fmt.Errorf("must be > 0")
	}
	return speed, nil
}

func parseClockTime(input string) (float64, error) {
	value := strings.TrimSpace(input)
	parts := strings.Split(value, ":")
	if len(parts) != 2 {
		return 0, fmt.Errorf("expected MM:SS")
	}
	minutes, err := strconv.Atoi(strings.TrimSpace(parts[0]))
	if err != nil {
		return 0, err
	}
	seconds, err := strconv.Atoi(strings.TrimSpace(parts[1]))
	if err != nil {
		return 0, err
	}
	if minutes < 0 || seconds < 0 || seconds >= 60 {
		return 0, fmt.Errorf("expected MM:SS with 0<=SS<60")
	}
	return float64(minutes*60 + seconds), nil
}
