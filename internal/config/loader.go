package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

func Load(path string) (*RuleSet, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("Cannot Open rules file: %w", err)
	}
	defer file.Close()

	var rules RuleSet
	decoder := yaml.NewDecoder(file)
	if err := decoder.Decode(&rules); err != nil {
		return nil, fmt.Errorf("Cannot parse rules file: %w", err)
	}

	return &rules, nil
}

func LoadConfigWorker() (*RuleSet, error) {
	// TODO: write the worker that would load the config file every 10sec.
	return nil, nil
}
