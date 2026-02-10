// Package waterbill provides functions for water bill calculation.
package waterbill

import (
	"errors"
	"fmt"
)

// WaterUsage calculates water consumption using meter readings.
func WaterUsage(prev, curr float64) (float64, error) {
	if prev < 0 || curr < 0 {
		return 0, errors.New("negative meter readings")
	}
	if curr < prev {
		return 0, errors.New("current reading less than previous")
	}
	return curr - prev, nil
}

// WaterCost calculates the cost of water usage.
func WaterCost(cubic, tariff float64) (float64, error) {
	if cubic < 0 || tariff < 0 {
		return 0, errors.New("invalid input values")
	}
	return cubic * tariff, nil
}

// ApplyPenalty applies a penalty percentage to cost using pointer.
func ApplyPenalty(cost *float64, percent float64) error {
	if cost == nil {
		return errors.New("nil pointer")
	}
	if percent < 0 {
		return errors.New("negative percent")
	}
	*cost += *cost * percent / 100
	return nil
}

// FormatReport formats the water bill report.
func FormatReport(owner string, cubic, cost float64) (string, error) {
	if owner == "" {
		return "", errors.New("owner is empty")
	}
	return fmt.Sprintf(
		"Owner: %s\nWater: %.2f m³\nCost: %.2f",
		owner, cubic, cost,
	), nil
}
