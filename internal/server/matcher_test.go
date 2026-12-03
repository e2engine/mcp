package server

import capabilitiesmodel "github.com/e2engine/capabilities/model"

func stringMatcher(value string) *capabilitiesmodel.StringMatcher {
	return &capabilitiesmodel.StringMatcher{
		Operator: capabilitiesmodel.StringMatchOperatorEquals,
		Value:    value,
	}
}
