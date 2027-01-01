package main

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"

	sdk "github.com/campusos/CampusOS/sdk/admin-plugins"
)

type outcome struct {
	sdk.Filter
	Rule int    `json:"rule,omitempty"`
	Hint string `json:"hint,omitempty"`
}

type coverage struct {
	Publisher         string    `json:"publisher"`
	Plugin            string    `json:"plugin"`
	Version           string    `json:"version"`
	SignatureVerified bool      `json:"signatureVerified"`
	Cases             int       `json:"cases"`
	WithHint          int       `json:"withHint"`
	FirstHits         []int     `json:"firstHits"`
	Shadowed          []int     `json:"shadowedRules"`
	Examples          []outcome `json:"examples"`
}

func trusted(path string) (sdk.Verified, error) {
	keys, err := sdk.Trust(os.Getenv(keyEnv))
	if err != nil {
		return sdk.Verified{}, err
	}
	data, err := read(path, sdk.MaxEnvelope)
	if err != nil {
		return sdk.Verified{}, err
	}
	return sdk.Verify(data, keys)
}

func preview(path string, out io.Writer) error {
	var m sdk.Manifest
	signed := strings.EqualFold(filepath.Ext(path), ".cosadmin")
	if signed {
		verified, err := trusted(path)
		if err != nil {
			return err
		}
		m = verified.Manifest
	} else {
		raw, err := read(path, sdk.MaxPayload)
		if err != nil {
			return err
		}
		m, err = sdk.Parse(raw)
		if err != nil {
			return err
		}
	}
	report := coverage{
		Publisher: m.Publisher, Plugin: m.ID, Version: m.Version, SignatureVerified: signed,
		FirstHits: make([]int, len(m.Rules)), Shadowed: []int{},
	}
	for _, row := range sdk.Examples() {
		item := outcome{Filter: row}
		if i, found := sdk.FirstRule(m.Rules, row); found {
			item.Rule = i + 1
			item.Hint = m.Rules[i].Hint
			report.WithHint++
			report.FirstHits[i]++
		}
		report.Examples = append(report.Examples, item)
	}
	report.Cases = len(report.Examples)
	for i, hits := range report.FirstHits {
		if hits == 0 {
			report.Shadowed = append(report.Shadowed, i+1)
		}
	}
	encoder := json.NewEncoder(out)
	encoder.SetIndent("", "  ")
	return encoder.Encode(report)
}
