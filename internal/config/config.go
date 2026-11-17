package config

import (
	"encoding/json"
	"os"
)

type Kind string

const (
	KindAgent  Kind = "agent"
	KindScript Kind = "script"
	KindHuman  Kind = "human"
	KindDone   Kind = "done"
)

type Stage struct {
	ID   string `json:"id"`
	Kind Kind   `json:"kind"`
}

func Load(path string) ([]Stage, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var file struct {
		Stages []Stage `json:"stages"`
	}
	if err := json.Unmarshal(data, &file); err != nil {
		return nil, err
	}
	return file.Stages, nil
}
