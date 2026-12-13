package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

func loadData(path string, entries []string) (map[string]any, error) {
	data := make(map[string]any, len(entries))

	if path != "" {
		source, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("read data file %q: %w", path, err)
		}

		err = json.Unmarshal(source, &data)
		if err != nil {
			return nil, fmt.Errorf("parse data file %q: %w", path, err)
		}

		if data == nil {
			return nil, fmt.Errorf("data file %q must contain a JSON object", path)
		}
	}

	for _, entry := range entries {
		key, value, found := strings.Cut(entry, ":")
		if !found || key == "" {
			return nil, fmt.Errorf("invalid data %q: expected key:value with a non-empty key", entry)
		}

		data[key] = value
	}

	return data, nil
}
