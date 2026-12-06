package main

import (
	"fmt"
	"nsrcgii/srcapp"
	"strconv"
	"strings"
)

const raceBuildPointsOnly = "Build Points only"

var racePriorityOptions = []string{raceBuildPointsOnly, "A", "B", "C", "D", "E"}

// Parse the editor's values before changing the character or exporting a file.
func parseRaceEditor(name, cost, priority, traits string, modifiers map[string]string) (*srcapp.RaceDefinition, error) {
	points, err := strconv.Atoi(strings.TrimSpace(cost))
	if err != nil {
		return nil, fmt.Errorf("Build Point cost must be a whole number")
	}
	if priority == "" {
		return nil, fmt.Errorf("choose a race Priority or Build Points only")
	}
	if priority == raceBuildPointsOnly {
		priority = ""
	}
	race := &srcapp.RaceDefinition{
		Name: strings.TrimSpace(name), BuildPointCost: points, Priority: priority,
		Traits: traits, Modifiers: map[string]int{},
	}
	for attribute, value := range modifiers {
		n, err := strconv.Atoi(strings.TrimSpace(value))
		if err != nil {
			return nil, fmt.Errorf("%s modifier must be a whole number", attribute)
		}
		race.Modifiers[attribute] = n
	}
	if err := race.Validate(); err != nil {
		return nil, err
	}
	return race, nil
}
