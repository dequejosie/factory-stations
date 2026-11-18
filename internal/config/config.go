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

var knownKinds = []Kind{KindAgent, KindScript, KindHuman, KindDone}

const EntryManual = "manual"

type Transition struct {
	When string `json:"when"`
	To   string `json:"to"`
}

type Stage struct {
	ID          string                     `json:"id"`
	Name        string                     `json:"name"`
	Kind        Kind                       `json:"kind"`
	Column      string                     `json:"column"`
	Skills      []string                   `json:"skills"`
	Run         string                     `json:"run"`
	Lane        string                     `json:"lane"`
	Entry       string                     `json:"entry"`
	Transitions []Transition               `json:"transitions"`
	OnError     string                     `json:"onError"`
	OnTimeout   string                     `json:"onTimeout"`
	Trigger     string                     `json:"trigger"`
	Settings    map[string]json.RawMessage `json:"settings"`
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
	if err := Validate(file.Stages); err != nil {
		return nil, err
	}
	return file.Stages, nil
}
