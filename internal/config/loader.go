package config

import (
	"fmt"
	"os"
	"sync/atomic"
	"time"

	"gopkg.in/yaml.v3"
)

const configPath = "configs/rules.yaml"
const sleepDuration = 10

var LimiterRules atomic.Pointer[RuleSet]

// Load opens, decodes, and validates the YAML configuration at path.
// It returns an error if the file cannot be read, decoded, or validated.
func Load(path string) (*RuleSet, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("Cannot Open rules file: %w", err)
	}
	defer file.Close()

	var rules RuleSet
	decoder := yaml.NewDecoder(file)
	decoder.KnownFields(true)
	if err := decoder.Decode(&rules); err != nil {
		return nil, fmt.Errorf("Cannot parse rules file: %w", err)
	}

	if err := rules.Validate(); err != nil {
		return nil, err
	}

	return &rules, nil
}

// LoadDefault loads and validates the configuration from configPath.
func LoadDefault() error {
	rul, err := Load(configPath)
	if err != nil {
		return fmt.Errorf("Error loading rules: %w", err)
	} else {
		LimiterRules.Store(rul)
	}
	return nil
}

// LoadConfigWorker periodically reloads configPath and stores each successful
// load in LimiterRules. It returns immediately when a load fails.
func LoadConfigWorker() error {
	for {
		fmt.Println("Performing load operation: ", time.Now())
		rul, err := Load(configPath)
		if err != nil {
			return fmt.Errorf("Error loading rules: %w", err)
		} else {
			LimiterRules.Store(rul)
		}
		time.Sleep(time.Second * sleepDuration)
	}
}
