package main

import (
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"time"

	"go.temporal.io/server/common/dynamicconfig"
	"go.temporal.io/server/common/primitives/timestamp"
)

// value is a dynamic config value after conversion. Numbers (int, float, and duration in
// nanoseconds) are kept in num.
type value struct {
	num  float64
	b    bool
	s    string
	text string // how to print it
}

// convert turns a raw value into the rule's type the way the server's converters do
// (common/dynamicconfig/collection.go, the same code from v1.26.0 to v1.32.3). A value the server
// cannot convert makes the server use the default, so ok=false here means "not a finding".
func convert(typ string, raw any) (value, bool) {
	switch typ {
	case "bool":
		switch v := raw.(type) {
		case bool:
			return value{b: v, text: strconv.FormatBool(v)}, true
		case string:
			b, err := strconv.ParseBool(v)
			if err != nil {
				return value{}, false
			}
			return value{b: b, text: strconv.FormatBool(b)}, true
		}
	case "int":
		if n, ok := toInt(raw); ok {
			return value{num: float64(n), text: strconv.Itoa(n)}, true
		}
	case "float":
		if f, ok := toFloat(raw); ok {
			return value{num: f, text: strconv.FormatFloat(f, 'g', -1, 64)}, true
		}
	case "duration":
		var d time.Duration
		switch v := raw.(type) {
		case time.Duration:
			d = v
		case string:
			parsed, err := timestamp.ParseDurationDefaultSeconds(v)
			if err != nil {
				return value{}, false
			}
			d = parsed
		default:
			// The server treats a number as seconds.
			if n, ok := toInt(raw); ok {
				d = time.Duration(n) * time.Second
			} else if f, ok := toFloat(raw); ok {
				d = time.Duration(f * float64(time.Second))
			} else {
				return value{}, false
			}
		}
		return value{num: float64(d), text: d.String()}, true
	case "string":
		if s, ok := raw.(string); ok {
			return value{s: s, text: strconv.Quote(s)}, true
		}
	}
	return value{}, false
}

func toInt(raw any) (int, bool) {
	switch v := raw.(type) {
	case int:
		return v, true
	case int8:
		return int(v), true
	case int16:
		return int(v), true
	case int32:
		return int(v), true
	case int64:
		return int(v), true
	case uint:
		return int(v), true
	case uint8:
		return int(v), true
	case uint16:
		return int(v), true
	case uint32:
		return int(v), true
	case uint64:
		return int(v), true
	}
	return 0, false
}

func toFloat(raw any) (float64, bool) {
	switch v := raw.(type) {
	case float32:
		return float64(v), true
	case float64:
		return v, true
	}
	if n, ok := toInt(raw); ok {
		return float64(n), true
	}
	return 0, false
}

func (v value) equal(o value) bool {
	return v.num == o.num && v.b == o.b && v.s == o.s
}

// structConverters are the server's own converters for structured values, keyed by lowercase
// name. A value the server's converter refuses is ignored by the server, so it is not a finding.
var structConverters = map[string]func(any) (any, error){
	"matching.partitionscaler": func(v any) (any, error) {
		return dynamicconfig.ConvertSimplePartitionScalerSettings(v)
	},
}

// structField reads one field of a structured value, matching the name the way mapstructure does
// (strings.EqualFold), and returns it as a number.
func structField(key, field string, raw any) (value, bool) {
	conv := structConverters[strings.ToLower(key)]
	if conv == nil {
		return value{}, false
	}
	out, err := conv(raw)
	if err != nil {
		return value{}, false
	}
	rv := reflect.ValueOf(out)
	f := rv.FieldByNameFunc(func(n string) bool { return strings.EqualFold(n, field) })
	if !f.IsValid() {
		return value{}, false
	}
	switch f.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return value{num: float64(f.Int()), text: strconv.FormatInt(f.Int(), 10)}, true
	case reflect.Float32, reflect.Float64:
		return value{num: f.Float(), text: strconv.FormatFloat(f.Float(), 'g', -1, 64)}, true
	}
	return value{}, false
}

// Finding is one result. Warning is true when the rule breaks a cluster only under a fact the file
// cannot show.
type Finding struct {
	Key        string
	Constraint string
	Value      string
	Detail     string
	Warning    bool
	Rule       Rule
}

// LoadError means the server itself would not load the file.
type LoadError struct{ Err error }

func (e *LoadError) Error() string { return e.Err.Error() }

// Check loads a dynamic config file with the server's own YAML loader and applies every rule that
// covers the release. The loader's warnings (unknown keys, type problems) are left to
// temporal-server validate-dynamic-config.
func Check(contents []byte, rel Release, rs *RuleSet) ([]Finding, error) {
	lr := dynamicconfig.LoadYamlFile(contents)
	if len(lr.Errors) > 0 {
		return nil, &LoadError{errors.Join(lr.Errors...)}
	}
	m := lr.Map
	// Only entries the server can ever match count (see precedence.go).
	get := func(key string) []dynamicconfig.ConstrainedValue {
		var cvs []dynamicconfig.ConstrainedValue
		for _, cv := range m[dynamicconfig.MakeKey(key)] {
			if usable(key, cv.Constraints) {
				cvs = append(cvs, cv)
			}
		}
		return cvs
	}

	var out []Finding
	for _, r := range rs.Rules {
		if !r.AppliesTo(rel) {
			continue
		}
		add := func(key string, c dynamicconfig.Constraints, val, detail string, warn bool) {
			out = append(out, Finding{
				Key: key, Constraint: formatConstraints(c), Value: val, Detail: detail,
				Warning: warn || r.OnlyIf != "", Rule: r,
			})
		}
		for _, key := range r.Keys {
			cvs := get(key)
			switch r.Kind {
			case "forbidden-value":
				forbidden, _ := convert(r.Type, r.Forbidden)
				for _, cv := range cvs {
					v, ok := convert(r.Type, cv.Value)
					if !ok || !v.equal(forbidden) {
						continue
					}
					if r.UnlessSet != "" && setAboveZero(get(r.UnlessSet), cv.Constraints) {
						continue
					}
					add(key, cv.Constraints, v.text, "", false)
				}
			case "allowed-values":
				var allowed []value
				var texts []string
				for _, a := range r.Allowed {
					av, _ := convert(r.Type, a)
					allowed = append(allowed, av)
					texts = append(texts, av.text)
				}
				for _, cv := range cvs {
					v, ok := convert(r.Type, cv.Value)
					if !ok {
						continue
					}
					known := false
					for _, av := range allowed {
						known = known || v.equal(av)
					}
					if !known {
						add(key, cv.Constraints, v.text, "allowed: "+strings.Join(texts, ", "), false)
					}
				}
			case "changed-from-default":
				def, _ := convert(r.Type, r.Defaults[key])
				for _, cv := range cvs {
					v, ok := convert(r.Type, cv.Value)
					if !ok || v.equal(def) {
						continue
					}
					add(key, cv.Constraints, v.text, "the default is "+def.text, false)
				}
			case "below":
				below, _ := convert(r.Type, r.Below)
				for _, cv := range cvs {
					v, ok := convert(r.Type, cv.Value)
					if !ok {
						continue
					}
					if v.num < below.num {
						add(key, cv.Constraints, v.text, "below "+below.text, false)
					} else if r.WarnBelow != nil {
						wb, _ := convert(r.Type, r.WarnBelow)
						if v.num < wb.num {
							add(key, cv.Constraints, v.text,
								"below "+wb.text+": a problem only if "+r.Context, true)
						}
					}
				}
			case "above":
				above, _ := convert("float", r.Above)
				for _, cv := range cvs {
					var v value
					var ok bool
					if r.Type == "map" {
						v, ok = structField(key, r.Field, cv.Value)
					} else {
						v, ok = convert(r.Type, cv.Value)
					}
					if !ok || v.num <= above.num {
						continue
					}
					name := key
					if r.Field != "" {
						name = key + " (field " + r.Field + ")"
					}
					add(name, cv.Constraints, v.text, "above "+above.text, false)
				}
			case "equal-to-other":
				otherCvs := get(r.Other)
				if len(cvs) == 0 && len(otherCvs) == 0 {
					continue
				}
				shared, sharedFromDefault := sharedValue(r, otherCvs)
				if shared.num <= 0 {
					continue
				}
				sharedText := r.Other + " = " + shared.text
				if sharedFromDefault {
					sharedText += " (its default; the file does not set it)"
				}
				if len(cvs) == 0 {
					def, _ := convert(r.Type, r.Defaults[key])
					if def.equal(shared) {
						add(key, dynamicconfig.Constraints{}, def.text+" (its default; the file does not set it)",
							"equal to "+sharedText, false)
					}
					continue
				}
				for _, cv := range cvs {
					v, ok := convert(r.Type, cv.Value)
					if ok && v.num > 0 && v.equal(shared) {
						add(key, cv.Constraints, v.text, "equal to "+sharedText, false)
					}
				}
			}
		}
	}
	return out, nil
}

// sharedValue is the unconstrained value of the shared limit, or its default when the file does
// not set one.
func sharedValue(r Rule, cvs []dynamicconfig.ConstrainedValue) (value, bool) {
	for _, cv := range cvs {
		if cv.Constraints == (dynamicconfig.Constraints{}) {
			if v, ok := convert(r.Type, cv.Value); ok {
				return v, false
			}
		}
	}
	def, _ := convert(r.Type, r.Defaults[r.Other])
	return def, true
}

// setAboveZero reports whether a key has a value above 0 for the same constraints or with none.
func setAboveZero(cvs []dynamicconfig.ConstrainedValue, c dynamicconfig.Constraints) bool {
	for _, cv := range cvs {
		if cv.Constraints != c && cv.Constraints != (dynamicconfig.Constraints{}) {
			continue
		}
		if f, ok := toFloat(cv.Value); ok && f > 0 {
			return true
		}
	}
	return false
}

func formatConstraints(c dynamicconfig.Constraints) string {
	var parts []string
	if c.Namespace != "" {
		parts = append(parts, "namespace="+c.Namespace)
	}
	if c.NamespaceID != "" {
		parts = append(parts, "namespaceId="+c.NamespaceID)
	}
	if c.TaskQueueName != "" {
		parts = append(parts, "taskQueueName="+c.TaskQueueName)
	}
	if c.TaskQueueType != 0 {
		parts = append(parts, "taskQueueType="+c.TaskQueueType.String())
	}
	if c.ShardID != 0 {
		parts = append(parts, fmt.Sprintf("shardId=%d", c.ShardID))
	}
	if c.TaskType != 0 {
		parts = append(parts, "taskType="+c.TaskType.String())
	}
	if c.Destination != "" {
		parts = append(parts, "destination="+c.Destination)
	}
	if c.ChasmTaskType != "" {
		parts = append(parts, "chasmTaskType="+c.ChasmTaskType)
	}
	if len(parts) == 0 {
		return "no constraints"
	}
	return strings.Join(parts, ", ")
}

// entryCount is the number of entries (value plus constraints) the server's loader reads from the
// file. 0 for an empty file, a file of comments only, or keys with no entries.
func entryCount(contents []byte) int {
	n := 0
	for _, cvs := range dynamicconfig.LoadYamlFile(contents).Map {
		n += len(cvs)
	}
	return n
}
