package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"strconv"
	"strings"
)

type dataEntry struct {
	kind  string
	value string
}

func loadData(entries []dataEntry) (map[string]any, error) {
	data := make(map[string]any, len(entries))

	for _, entry := range entries {
		if entry.kind == "data:file" {
			values, err := loadDataFile(entry.value)
			if err != nil {
				return nil, err
			}

			maps.Copy(data, values)

			continue
		}

		key, source, found := strings.Cut(entry.value, ":")
		if !found || key == "" {
			return nil, fmt.Errorf("invalid --%s %q: expected key:value with a non-empty key", entry.kind, entry.value)
		}

		value, err := parseDataValue(entry.kind, source)
		if err != nil {
			return nil, fmt.Errorf("invalid --%s value for key %q: %w", entry.kind, key, err)
		}

		data[key] = value
	}

	return data, nil
}

func loadDataFile(path string) (map[string]any, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("read data file %q: %w", path, err)
	}

	defer file.Close()

	value, err := decodeJSON(file)
	if err != nil {
		return nil, fmt.Errorf("parse data file %q: %w", path, err)
	}

	data, valid := value.(map[string]any)
	if !valid {
		return nil, fmt.Errorf("data file %q must contain a JSON object", path)
	}

	return data, nil
}

func parseDataValue(kind, source string) (any, error) {
	switch kind {
	case "data":
		return source, nil
	case "data:bool":
		switch source {
		case "true":
			return true, nil
		case "false":
			return false, nil
		default:
			return nil, fmt.Errorf("expected true or false, got %q", source)
		}
	case "data:number":
		value, err := decodeJSON(strings.NewReader(source))
		if err != nil {
			return nil, fmt.Errorf("expected a JSON number: %w", err)
		}

		switch value.(type) {
		case int64, float64:
			return value, nil
		default:
			return nil, fmt.Errorf("expected a JSON number, got %q", source)
		}
	case "data:json":
		return decodeJSON(strings.NewReader(source))
	default:
		return nil, fmt.Errorf("unknown data type %q", kind)
	}
}

func decodeJSON(reader io.Reader) (any, error) {
	decoder := json.NewDecoder(reader)
	decoder.UseNumber()

	var value any

	err := decoder.Decode(&value)
	if err != nil {
		return nil, err
	}

	var extra any

	err = decoder.Decode(&extra)
	if !errors.Is(err, io.EOF) {
		if err != nil {
			return nil, err
		}

		return nil, fmt.Errorf("expected exactly one JSON value")
	}

	return normalizeNumbers(value)
}

func normalizeNumbers(value any) (any, error) {
	switch value := value.(type) {
	case json.Number:
		literal := value.String()
		if strings.ContainsAny(literal, ".eE") {
			return strconv.ParseFloat(literal, 64)
		}

		return strconv.ParseInt(literal, 10, 64)
	case map[string]any:
		for key, item := range value {
			normalized, err := normalizeNumbers(item)
			if err != nil {
				return nil, fmt.Errorf("key %q: %w", key, err)
			}

			value[key] = normalized
		}
	case []any:
		for index, item := range value {
			normalized, err := normalizeNumbers(item)
			if err != nil {
				return nil, fmt.Errorf("array index %d: %w", index, err)
			}

			value[index] = normalized
		}
	}

	return value, nil
}
