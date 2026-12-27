package config

type RuleSet struct {
	DefaultFailureMode string `yaml:"default_failure_mode"`
	Rules              []Rule `yaml:"rules"`
}

type Rule struct {
	Id       string `yaml:"id"`
	Endpoint string `yaml:"endpoint"`
	KeyBy    string `yaml:"key_by"`
	OnLimit  string `yaml:"on_limit"`
	Params   Params `yaml:"params"`
}

type Params struct {
	Capacity   int     `yaml:"capacity"`
	RefillRate float64 `yaml:"refill_rate"`
}
