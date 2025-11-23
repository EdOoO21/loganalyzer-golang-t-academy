package parsers

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func validateAndGetPaths(paths []string) ([]string, error) {
	if len(paths) == 0 {
		return nil, fmt.Errorf("no files got to analyze")
	}
	res := make([]string, 0, len(paths))
	for _, path := range paths {
		if strings.HasPrefix(path, "https://") || strings.HasPrefix(path, "http://") {
			res = append(res, path)
		} else {
			files, err := filepath.Glob(path)
			if err != nil {
				return nil, err
			}
			if len(files) == 0 {
				return nil, fmt.Errorf("no files found for pattern: %s", path)
			}
			pathIsFile := len(files) == 1 && files[0] == path
			for _, file := range files {
				info, err := os.Stat(file)
				if err != nil {
					return nil, err
				}
				if info.IsDir() {
					continue
				}
				if strings.HasSuffix(file, ".log") || strings.HasSuffix(file, ".txt") {
					res = append(res, file)
				} else if pathIsFile {
					return nil, fmt.Errorf("incorrect file type: %s", file)
				}
			}
		}
	}
	if len(res) == 0 {
		return nil, fmt.Errorf("no files found for paths/patterns: %s", paths)
	}
	return res, nil
}

func validateFormat(format string) error {
	if format != "json" && format != "markdown" {
		return fmt.Errorf("incorrect output format: %s, have to be json or markdown", format)
	}
	return nil
}

func validateOutput(format, output string) error {
	if !((format == "json" && strings.HasSuffix(output, ".json")) ||
		(format == "markdown" && strings.HasSuffix(output, ".md"))) {
		return fmt.Errorf("mismatch types of output path and format: %s and %s", output, format)
	}
	return nil
}

func validateTime(fromTime, toTime *time.Time) error {
	if !toTime.IsZero() && !fromTime.IsZero() &&
		(fromTime.Equal(*toTime) || fromTime.After(*toTime)) {
		return fmt.Errorf("from time is >= to time")
	}
	return nil
}
