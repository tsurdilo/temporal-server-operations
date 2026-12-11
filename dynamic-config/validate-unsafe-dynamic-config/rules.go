package main

import (
	_ "embed"
	"fmt"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

//go:embed rules.yaml
var embeddedRules []byte

// Rule is one entry of rules.yaml. The header of rules.yaml documents every field.
type Rule struct {
	Keys      []string       `yaml:"keys"`
	Kind      string         `yaml:"kind"`
	Type      string         `yaml:"type"`
	Forbidden any            `yaml:"forbidden"`
	Allowed   []any          `yaml:"allowed"`
	UnlessSet string         `yaml:"unless_set"`
	Other     string         `yaml:"other"`
	Defaults  map[string]any `yaml:"defaults"`
	Below     any            `yaml:"below"`
	WarnBelow any            `yaml:"warn_below"`
	Above     any            `yaml:"above"`
	Field     string         `yaml:"field"`
	Context   string         `yaml:"context"`
	OnlyIf    string         `yaml:"only_if"`
	Releases  string         `yaml:"releases"`
	Problem   string         `yaml:"problem"`
	Why       string         `yaml:"why"`
}

// RuleSet is the whole rules.yaml file.
type RuleSet struct {
	Supported struct {
		From string `yaml:"from"`
		To   string `yaml:"to"`
	} `yaml:"supported"`
	Rules []Rule `yaml:"rules"`
}

var kinds = map[string]bool{
	"forbidden-value":      true,
	"changed-from-default": true,
	"equal-to-other":       true,
	"below":                true,
	"above":                true,
	"allowed-values":       true,
}

var types = map[string]bool{"bool": true, "int": true, "float": true, "duration": true, "string": true, "map": true}

// LoadRules parses and validates a rules file.
func LoadRules(data []byte) (*RuleSet, error) {
	var rs RuleSet
	if err := yaml.Unmarshal(data, &rs); err != nil {
		return nil, fmt.Errorf("rules: %w", err)
	}
	if _, err := ParseRelease(rs.Supported.From); err != nil {
		return nil, fmt.Errorf("rules: supported.from: %w", err)
	}
	if _, err := ParseRelease(rs.Supported.To); err != nil {
		return nil, fmt.Errorf("rules: supported.to: %w", err)
	}
	for i, r := range rs.Rules {
		where := fmt.Sprintf("rules[%d] %v", i, r.Keys)
		if len(r.Keys) == 0 {
			return nil, fmt.Errorf("%s: no keys", where)
		}
		if !kinds[r.Kind] {
			return nil, fmt.Errorf("%s: unknown kind %q", where, r.Kind)
		}
		if !types[r.Type] {
			return nil, fmt.Errorf("%s: unknown type %q", where, r.Type)
		}
		if _, _, err := parseRange(r.Releases); err != nil {
			return nil, fmt.Errorf("%s: releases: %w", where, err)
		}
		if r.Problem == "" || r.Why == "" {
			return nil, fmt.Errorf("%s: problem and why are required", where)
		}
		switch r.Kind {
		case "forbidden-value":
			if r.Forbidden == nil {
				return nil, fmt.Errorf("%s: forbidden is required", where)
			}
			if _, ok := convert(r.Type, r.Forbidden); !ok {
				return nil, fmt.Errorf("%s: forbidden %v is not a %s", where, r.Forbidden, r.Type)
			}
		case "allowed-values":
			if len(r.Allowed) == 0 {
				return nil, fmt.Errorf("%s: allowed is required", where)
			}
			for _, a := range r.Allowed {
				if _, ok := convert(r.Type, a); !ok {
					return nil, fmt.Errorf("%s: allowed %v is not a %s", where, a, r.Type)
				}
			}
		case "changed-from-default":
			for _, k := range r.Keys {
				d, ok := r.Defaults[k]
				if !ok {
					return nil, fmt.Errorf("%s: no default for %s", where, k)
				}
				if _, ok := convert(r.Type, d); !ok {
					return nil, fmt.Errorf("%s: default of %s is not a %s", where, k, r.Type)
				}
			}
		case "equal-to-other":
			if r.Other == "" || len(r.Keys) != 1 {
				return nil, fmt.Errorf("%s: equal-to-other needs one key and other", where)
			}
			for _, k := range []string{r.Keys[0], r.Other} {
				if _, ok := convert(r.Type, r.Defaults[k]); !ok {
					return nil, fmt.Errorf("%s: default of %s missing or not a %s", where, k, r.Type)
				}
			}
		case "below":
			if _, ok := convert(r.Type, r.Below); !ok {
				return nil, fmt.Errorf("%s: below is required and must be a %s", where, r.Type)
			}
			if r.WarnBelow != nil {
				if _, ok := convert(r.Type, r.WarnBelow); !ok || r.Context == "" {
					return nil, fmt.Errorf("%s: warn_below must be a %s and needs context", where, r.Type)
				}
			}
		case "above":
			if r.Type == "map" {
				if r.Field == "" {
					return nil, fmt.Errorf("%s: a map rule needs field", where)
				}
				if structConverters[strings.ToLower(r.Keys[0])] == nil {
					return nil, fmt.Errorf("%s: no structured converter for %s", where, r.Keys[0])
				}
			}
			if _, ok := convert("float", r.Above); !ok {
				return nil, fmt.Errorf("%s: above is required and must be a number", where)
			}
		}
	}
	return &rs, nil
}

// Release is a server release. Patch is -1 when only the minor release was given.
type Release struct {
	Major, Minor, Patch int
}

func (r Release) String() string {
	if r.Patch < 0 {
		return fmt.Sprintf("v%d.%d", r.Major, r.Minor)
	}
	return fmt.Sprintf("v%d.%d.%d", r.Major, r.Minor, r.Patch)
}

// ParseRelease reads "1.30", "1.30.2" or "v1.30.2".
func ParseRelease(s string) (Release, error) {
	s = strings.TrimPrefix(strings.TrimSpace(s), "v")
	parts := strings.Split(s, ".")
	if len(parts) < 2 || len(parts) > 3 {
		return Release{}, fmt.Errorf("%q is not a release like 1.30 or 1.30.2", s)
	}
	nums := []int{0, 0, -1}
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return Release{}, fmt.Errorf("%q is not a release like 1.30 or 1.30.2", s)
		}
		nums[i] = n
	}
	return Release{nums[0], nums[1], nums[2]}, nil
}

// SameMinor reports whether two releases share major and minor.
func (r Release) SameMinor(o Release) bool { return r.Major == o.Major && r.Minor == o.Minor }

// minorLess compares major.minor only.
func (r Release) minorLess(o Release) bool {
	if r.Major != o.Major {
		return r.Major < o.Major
	}
	return r.Minor < o.Minor
}

// atLeast reports r >= lower. A release given without a patch counts as the latest patch of its
// minor release; a bound written without a patch means patch 0.
func (r Release) atLeast(lower Release) bool {
	if !r.SameMinor(lower) {
		return lower.minorLess(r)
	}
	if r.Patch < 0 || lower.Patch < 0 {
		return true
	}
	return r.Patch >= lower.Patch
}

// atMost reports r <= upper. An upper bound without a patch covers every patch of that minor.
func (r Release) atMost(upper Release) bool {
	if !r.SameMinor(upper) {
		return r.minorLess(upper)
	}
	if r.Patch < 0 || upper.Patch < 0 {
		return true
	}
	return r.Patch <= upper.Patch
}

// parseRange reads "1.26-", "1.26.2-" or "1.26-1.29". hi is nil for an open range.
func parseRange(s string) (Release, *Release, error) {
	lo, hi, ok := strings.Cut(s, "-")
	if !ok {
		return Release{}, nil, fmt.Errorf("%q is not a range like 1.26- or 1.26-1.29", s)
	}
	l, err := ParseRelease(lo)
	if err != nil {
		return Release{}, nil, err
	}
	if hi == "" {
		return l, nil, nil
	}
	h, err := ParseRelease(hi)
	if err != nil {
		return Release{}, nil, err
	}
	return l, &h, nil
}

// AppliesTo reports whether the rule covers the release.
func (r Rule) AppliesTo(rel Release) bool {
	lo, hi, err := parseRange(r.Releases)
	if err != nil {
		return false
	}
	if !rel.atLeast(lo) {
		return false
	}
	return hi == nil || rel.atMost(*hi)
}
