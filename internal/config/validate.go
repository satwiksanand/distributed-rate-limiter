package config

import "fmt"

// validation for the default_failure_mode field of rules.yaml config file.
// This function checks if the values provided are one of "fail_open" or "fail_closed" or not.
func defaultFailureModeValidation(rs string) error {
	if rs != "fail_open" && rs != "fail_closed" {
		return fmt.Errorf("unsupported 'default_failure_mode': %q", rs)
	}
	return nil
}

func idValidation(idSet *map[string]bool, id string) error {
	if id == "" {
		return fmt.Errorf("id should not be empty")
	} else if _, exists := (*idSet)[id]; exists {
		return fmt.Errorf("duplicate id: %q", id)
	} else {
		(*idSet)[id] = true
	}
	return nil
}

func endPointValidation(endPointSet *map[string]bool, endpoint string) error {
	if endpoint == "" {
		return fmt.Errorf("api endpoint cannot be empty")
	} else if _, exists := (*endPointSet)[endpoint]; exists {
		return fmt.Errorf("duplicate endpoint: %q", endpoint)
	}
	return nil
}

func onLimitValidation(onLimit string) error {
	if onLimit != "drop" && onLimit != "queue" {
		return fmt.Errorf("Invalid on_limit parameter: %q", onLimit)
	}
	return nil
}

func paramValidation(param Params) error {
	if param.Capacity <= 0 {
		return fmt.Errorf("token bucket capacity cannot be non-positive")
	} else if param.RefillRate > float64(param.Capacity) {
		return fmt.Errorf("refill_rate cannot be larger than bucket capacity")
	} else if param.RefillRate <= 0 {
		return fmt.Errorf("refill_rate cannot be a non-positive number.")
	}
	return nil
}

func (rs *RuleSet) Validate() error {
	if err := defaultFailureModeValidation(rs.DefaultFailureMode); err != nil {
		return err
	}

	//id for each rule should be unique
	idSet := make(map[string]bool)
	endPointSet := make(map[string]bool)

	for _, rule := range rs.Rules {
		//id should not be empty and should be unique
		if err := idValidation(&idSet, rule.Id); err != nil {
			return err
		}

		//endpoint validation
		if err := endPointValidation(&endPointSet, rule.Endpoint); err != nil {
			return err
		}

		//on_limit validation
		if err := onLimitValidation(rule.OnLimit); err != nil {
			return err
		}

		//params validation
		if err := paramValidation(rule.Params); err != nil {
			return err
		}
	}

	return nil
}
