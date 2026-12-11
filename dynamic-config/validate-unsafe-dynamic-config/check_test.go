package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
	"time"

	"gopkg.in/yaml.v3"
)

func rules(t *testing.T) *RuleSet {
	t.Helper()
	rs, err := LoadRules(embeddedRules)
	if err != nil {
		t.Fatal(err)
	}
	return rs
}

func rel(t *testing.T, s string) Release {
	t.Helper()
	r, err := ParseRelease(s)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

type entry struct {
	Constraints map[string]any `yaml:"constraints,omitempty"`
	Value       any            `yaml:"value"`
}

func file(t *testing.T, m map[string][]entry) []byte {
	t.Helper()
	b, err := yaml.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func run1(t *testing.T, release string, m map[string][]entry) []Finding {
	t.Helper()
	f, err := Check(file(t, m), rel(t, release), rules(t))
	if err != nil {
		t.Fatal(err)
	}
	return f
}

// releaseOf returns the lowest release a rule applies to, as text.
func releaseOf(r Rule) string {
	lo, _, _ := parseRange(r.Releases)
	if lo.Patch < 0 {
		lo.Patch = 0
	}
	return fmt.Sprintf("%d.%d.%d", lo.Major, lo.Minor, lo.Patch)
}

// constraintFor returns one constraint the server can match for the key, or nil for a global key.
func constraintFor(key string) map[string]any {
	switch precedenceOf(key) {
	case precNamespace, precDestination:
		return map[string]any{"namespace": "ns1"}
	case precTaskQueue:
		return map[string]any{"taskQueueName": "tq1"}
	case precShardID:
		return map[string]any{"shardID": 1}
	case precTaskType:
		return map[string]any{"historyTaskType": "TransferActivityTask"}
	case precNamespaceID:
		return map[string]any{"namespaceID": "id1"}
	}
	return nil
}

// badAndGood returns a raw value that breaks the rule for the key, and one right next to it that
// does not.
func badAndGood(t *testing.T, r Rule, key string) (any, any) {
	t.Helper()
	num := func(raw any) float64 { v, _ := convert(r.Type, raw); return v.num }
	dur := func(raw any) time.Duration { return time.Duration(num(raw)) }
	switch r.Kind {
	case "forbidden-value":
		switch r.Type {
		case "bool":
			b, _ := convert("bool", r.Forbidden)
			return b.b, !b.b
		case "duration":
			return r.Forbidden, "1s"
		default:
			return r.Forbidden, 1
		}
	case "changed-from-default":
		d := r.Defaults[key]
		switch r.Type {
		case "int":
			return int(num(d)) + 1, d
		case "float":
			return num(d) - 0.05, d
		case "duration":
			return (dur(d) + time.Second).String(), fmt.Sprintf("%dms", dur(d).Milliseconds())
		}
	case "below":
		if r.WarnBelow != nil {
			// The value right next to the warning band is not flagged at all.
			return num(r.Below) / 2, r.WarnBelow
		}
		switch r.Type {
		case "int":
			return int(num(r.Below)) - 1, r.Below
		case "float":
			return num(r.Below) / 2, r.Below
		case "duration":
			return (dur(r.Below) - time.Second).String(), r.Below
		}
	case "above":
		if r.Type == "map" {
			return map[string]any{r.Field: 1}, map[string]any{r.Field: 0}
		}
		if r.Type == "duration" {
			return (dur(r.Above) + time.Second).String(), dur(r.Above).String()
		}
	case "allowed-values":
		return "not-a-mode", r.Allowed[len(r.Allowed)-1]
	}
	t.Fatalf("no test values for %s %s", r.Kind, r.Type)
	return nil, nil
}

// 1. Every baseline file is clean, and the supported range matches the baseline directory.
func TestBaselineFilesAreClean(t *testing.T) {
	rs := rules(t)
	files, _ := filepath.Glob("../baseline/baseline-v*.yaml")
	if len(files) == 0 {
		t.Fatal("no baseline files found")
	}
	var minors []string
	for _, f := range files {
		m := regexp.MustCompile(`baseline-v(\d+\.\d+)\.yaml$`).FindStringSubmatch(f)
		minors = append(minors, m[1])
		contents, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		findings, err := Check(contents, rel(t, m[1]), rs)
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		for _, fd := range findings {
			t.Errorf("%s: %s [%s] = %s", f, fd.Key, fd.Constraint, fd.Value)
		}
	}
	sort.Slice(minors, func(i, j int) bool { return rel(t, minors[i]).minorLess(rel(t, minors[j])) })
	if minors[0] != rs.Supported.From || minors[len(minors)-1] != rs.Supported.To {
		t.Errorf("rules.yaml supported %s-%s, baseline files %s-%s",
			rs.Supported.From, rs.Supported.To, minors[0], minors[len(minors)-1])
	}
}

// 2 and 3. For every rule and key: the bad value is flagged with no constraints and with a
// constraint the server can match; the value right next to it is not flagged.
func TestEveryRule(t *testing.T) {
	for _, r := range rules(t).Rules {
		for _, key := range r.Keys {
			name := key + "/" + r.Kind
			t.Run(name, func(t *testing.T) {
				release := releaseOf(r)
				if r.Kind == "equal-to-other" {
					got := run1(t, release, map[string][]entry{key: {{Value: 500}}, r.Other: {{Value: 500}}})
					expectOne(t, got, key, r)
					got = run1(t, release, map[string][]entry{key: {{Value: 400}}, r.Other: {{Value: 500}}})
					expectNone(t, got)
					if c := constraintFor(key); c != nil {
						got = run1(t, release, map[string][]entry{
							key: {{Constraints: c, Value: 500}}, r.Other: {{Value: 500}}})
						expectOne(t, got, key, r)
					}
					return
				}
				bad, good := badAndGood(t, r, key)
				expectOne(t, run1(t, release, map[string][]entry{key: {{Value: bad}}}), key, r)
				expectNone(t, run1(t, release, map[string][]entry{key: {{Value: good}}}))
				if c := constraintFor(key); c != nil {
					got := run1(t, release, map[string][]entry{key: {{Constraints: c, Value: bad}}})
					expectOne(t, got, key, r)
					if got[0].Constraint == "no constraints" {
						t.Errorf("constraint not reported: %s", got[0].Constraint)
					}
				}
			})
		}
	}
}

func expectOne(t *testing.T, got []Finding, key string, r Rule) {
	t.Helper()
	if len(got) != 1 {
		t.Fatalf("want 1 result for %s, got %d: %+v", key, len(got), got)
	}
	if !strings.HasPrefix(got[0].Key, key) || got[0].Rule.Why != r.Why {
		t.Errorf("wrong result: %+v", got[0])
	}
	if got[0].Warning != (r.OnlyIf != "") {
		t.Errorf("%s: warning=%v, rule only_if=%q", key, got[0].Warning, r.OnlyIf)
	}
}

func expectNone(t *testing.T, got []Finding) {
	t.Helper()
	if len(got) != 0 {
		t.Errorf("want no result, got %+v", got)
	}
}

// Values are converted the way the server converts them.
func TestServerConversions(t *testing.T) {
	for _, v := range []any{"0", 0, "0s", "0m", 0.0} {
		got := run1(t, "1.32", map[string][]entry{"history.workflowIdReuseMinimalInterval": {{Value: v}}})
		if len(got) != 1 {
			t.Errorf("duration %#v: want 1 finding, got %d", v, len(got))
		}
	}
	for _, v := range []any{"false", "FALSE", "0", false} {
		got := run1(t, "1.32", map[string][]entry{"history.TaskDLQEnabled": {{Value: v}}})
		if len(got) != 1 {
			t.Errorf("bool %#v: want 1 finding, got %d", v, len(got))
		}
	}
	// A value the server cannot convert makes the server use the default: not a finding.
	for _, v := range []any{"abc", "no", []any{1}} {
		got := run1(t, "1.32", map[string][]entry{
			"history.workflowIdReuseMinimalInterval": {{Value: v}},
			"history.TaskDLQEnabled":                 {{Value: v}},
		})
		expectNone(t, got)
	}
}

// 4. Release range.
func TestReleaseRange(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "dc.yaml")
	if err := os.WriteFile(p, []byte("history.TaskDLQEnabled:\n  - value: true\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		release string
		code    int
		msg     string
	}{
		{"1.25", exitError, "v1.25 is not supported: this tool covers v1.26 to v1.32"},
		{"1.25.9", exitError, "is not supported:"},
		{"1.33", exitError, "v1.33 is not supported yet"},
		{"1.33.0", exitError, "Support will come with the baseline file for v1.33"},
		{"1.26", exitClean, ""},
		{"v1.32.3", exitClean, ""},
		{"banana", exitError, "is not a release"},
	}
	for _, c := range cases {
		var out, errb bytes.Buffer
		code := run([]string{"--release", c.release, p}, &out, &errb)
		if code != c.code || !strings.Contains(errb.String(), c.msg) {
			t.Errorf("%s: code %d stderr %q", c.release, code, errb.String())
		}
	}
	var out, errb bytes.Buffer
	if code := run([]string{p}, &out, &errb); code != exitError {
		t.Errorf("missing --release: code %d", code)
	}
}

// 5. Rules for settings that exist only on some releases fire only there.
func TestReleaseSpecificRules(t *testing.T) {
	bestEffort := map[string][]entry{"history.enableBestEffortDeleteTasksOnWorkflowUpdate": {{Value: true}}}
	if got := run1(t, "1.29.9", bestEffort); len(got) != 0 {
		t.Errorf("v1.29: %+v", got)
	}
	if got := run1(t, "1.30.0", bestEffort); len(got) != 1 || !got[0].Warning {
		t.Errorf("v1.30.0: want one warning, got %+v", got)
	}
	userData := map[string][]entry{"matching.getUserDataRefresh": {{Value: "0s"}}}
	if got := run1(t, "1.26.1", userData); len(got) != 0 {
		t.Errorf("v1.26.1: %+v", got)
	}
	for _, r := range []string{"1.26.2", "1.26", "1.27.0"} {
		if got := run1(t, r, userData); len(got) != 1 {
			t.Errorf("%s: want 1, got %+v", r, got)
		}
	}
	scaler := map[string][]entry{"matching.partitionScaler": {{Value: map[string]any{"BacklogCap": 5}}}}
	if got := run1(t, "1.31", scaler); len(got) != 0 {
		t.Errorf("v1.31 partitionScaler: %+v", got)
	}
}

// 7. Names and constraints are read like the server reads them.
func TestCaseAndConstraints(t *testing.T) {
	got := run1(t, "1.32", map[string][]entry{"History.TaskDLQEnabled": {{Value: false}}})
	if len(got) != 1 {
		t.Errorf("mixed-case key: want 1, got %d", len(got))
	}
	// A namespace constraint on a global setting is never matched by the server.
	got = run1(t, "1.32", map[string][]entry{
		"history.TaskDLQEnabled": {{Constraints: map[string]any{"namespace": "ns1"}, Value: false}}})
	expectNone(t, got)
	// taskQueueType without a task queue name is never matched for a task queue setting.
	got = run1(t, "1.32", map[string][]entry{
		"matching.updateAckInterval": {{Constraints: map[string]any{"taskType": "Workflow"}, Value: "0s"}}})
	expectNone(t, got)
	// Field names of structured values match regardless of case; an entry the server's converter
	// refuses is ignored by the server.
	got = run1(t, "1.32", map[string][]entry{"matching.partitionScaler": {{Value: map[string]any{"backlogcap": 7}}}})
	if len(got) != 1 {
		t.Errorf("lowercase backlogcap: want 1, got %d", len(got))
	}
	got = run1(t, "1.32", map[string][]entry{"matching.partitionScaler": {{Value: map[string]any{
		"BacklogCap": 7, "Ups": []any{map[string]any{"Window": "1ms", "TargetRate": 10}}}}}})
	expectNone(t, got)
}

// Rules with extra conditions.
func TestRuleConditions(t *testing.T) {
	// A per-pod persistence limit of 0 is fine while the service-wide limit is set.
	got := run1(t, "1.32", map[string][]entry{
		"history.persistenceMaxQPS": {{Value: 0}}, "history.persistenceGlobalMaxQPS": {{Value: 6000}}})
	expectNone(t, got)
	// The shared limit's default counts when the file does not set it.
	got = run1(t, "1.32", map[string][]entry{"frontend.rps": {{Value: 2400}}})
	if len(got) != 1 || !strings.Contains(got[0].Value, "its default") {
		t.Errorf("frontend.rps alone: %+v", got)
	}
	got = run1(t, "1.32", map[string][]entry{"frontend.namespaceRPS": {{Value: 2400}}})
	if len(got) != 1 || !strings.Contains(got[0].Detail, "its default") {
		t.Errorf("frontend.namespaceRPS alone: %+v", got)
	}
	// Archival limit: below 1 is a finding, from 1 up to 2 a warning.
	got = run1(t, "1.32", map[string][]entry{"history.archivalBackendMaxRPS": {{Value: 1.5}}})
	if len(got) != 1 || !got[0].Warning {
		t.Errorf("archival 1.5: %+v", got)
	}
}

// Exit codes: findings 1, warnings only 0, a file the server cannot load 2.
func TestExitCodes(t *testing.T) {
	dir := t.TempDir()
	write := func(name, s string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(s), 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	cases := map[string]int{
		write("bad.yaml", "history.TaskDLQEnabled:\n  - value: false\n"):                                          exitFindings,
		write("warn.yaml", "system.enableNamespaceNotActiveAutoForwarding:\n  - value: false\n"):                  exitClean,
		write("clean.yaml", "history.TaskDLQEnabled:\n  - value: true\n"):                                         exitClean,
		write("dup.yaml", "history.TaskDLQEnabled:\n  - value: true\nhistory.TaskDLQEnabled:\n  - value: true\n"): exitError,
		write("scalar.yaml", "history.TaskDLQEnabled: false\n"):                                                   exitError,
		filepath.Join(dir, "missing.yaml"):                                                                        exitError,
	}
	for p, want := range cases {
		var out, errb bytes.Buffer
		if code := run([]string{"--release", "1.32", p}, &out, &errb); code != want {
			t.Errorf("%s: code %d want %d\n%s%s", filepath.Base(p), code, want, out.String(), errb.String())
		}
	}
}

// 6. Sync with the playbook: every dynamic config named in the first column of the section 5
// tables has a rule, and every rule links to an anchor that exists.
func TestSyncWithPlaybook(t *testing.T) {
	rs := rules(t)
	pb, err := os.ReadFile("../../playbooks/production-baseline-dynamic-config.md")
	if err != nil {
		t.Skip("playbooks not found next to this tool")
	}
	text := string(pb)
	start := strings.Index(text, "## 5. Dynamic configs never to change")
	end := strings.Index(text, "## 6. ")
	if start < 0 || end < start {
		t.Fatal("section 5 not found")
	}
	have := map[string]bool{}
	for _, r := range rs.Rules {
		for _, k := range r.Keys {
			have[strings.ToLower(k)] = true
		}
	}
	keyRe := regexp.MustCompile("`([a-zA-Z]+\\.[A-Za-z.]+)`")
	for _, line := range strings.Split(text[start:end], "\n") {
		cells := strings.Split(line, "|")
		if len(cells) < 3 || strings.HasPrefix(line, "| Dynamic config") || strings.HasPrefix(line, "|---") {
			continue
		}
		for _, m := range keyRe.FindAllStringSubmatch(cells[1], -1) {
			if !have[strings.ToLower(m[1])] {
				t.Errorf("section 5 names %s, rules.yaml has no rule for it", m[1])
			}
		}
	}
	headRe := regexp.MustCompile(`(?m)^#+ (.*)$`)
	idRe := regexp.MustCompile(`id="([^"]+)"`)
	slug := func(h string) string {
		h = strings.ToLower(strings.TrimSpace(h))
		h = regexp.MustCompile(`[^\w\- ]`).ReplaceAllString(h, "")
		return strings.ReplaceAll(h, " ", "-")
	}
	for _, r := range rs.Rules {
		f, anchor, _ := strings.Cut(r.Why, "#")
		b, err := os.ReadFile(filepath.Join("../../playbooks", f))
		if err != nil {
			t.Errorf("%v: %s not found", r.Keys, f)
			continue
		}
		found := false
		for _, m := range idRe.FindAllStringSubmatch(string(b), -1) {
			found = found || m[1] == anchor
		}
		for _, m := range headRe.FindAllStringSubmatch(string(b), -1) {
			found = found || slug(m[1]) == anchor
		}
		if !found {
			t.Errorf("%v: anchor %s not found", r.Keys, r.Why)
		}
	}
}

// Positive, negative and mixed test data files. The expected results are written by hand, one line
// per result: "FINDING key [constraints]" or "WARNING key [constraints]".
func TestTestdataFiles(t *testing.T) {
	mixedCommon := []string{
		"FINDING history.workflowIdReuseMinimalInterval [namespace=payments]",
		"FINDING matching.updateAckInterval [no constraints]",
		"FINDING frontend.namespaceRPS [namespace=batch]",
		"FINDING matching.persistenceMaxQPS [no constraints]",
		"FINDING limit.historySize.error [namespace=batch]",
		"WARNING history.archivalBackendMaxRPS [no constraints]",
	}
	cases := []struct {
		file, release string
		code          int
		want          []string
	}{
		{"unsafe-all.yaml", "1.32", exitFindings, []string{
			"FINDING worker.enableNamespaceBatcher [no constraints]",
			"FINDING history.enableParentClosePolicy [namespace=payments]",
			"FINDING history.workflowIdReuseMinimalInterval [no constraints]",
			"FINDING matching.persistenceMaxQPS [no constraints]",
			"FINDING matching.updateAckInterval [taskQueueName=orders-tq]",
			"FINDING admin.matchingNamespaceToPartitionDispatchRate [no constraints]",
			"FINDING history.visibilityProcessorEnableCloseWorkflowCleanup [no constraints]",
			"FINDING limit.blobSize.error [no constraints]",
			"FINDING limit.historyCount.warn [namespace=payments]",
			"FINDING history.maxTotalUpdates.suggestContinueAsNewThreshold [no constraints]",
			"FINDING system.deadlock.Interval [no constraints]",
			"FINDING history.archivalBackendMaxRPS [no constraints]",
			"FINDING matching.partitionScaler (field BacklogCap) [no constraints]",
			"FINDING history.persistenceNamespaceMaxQPS [no constraints]",
			"WARNING history.standbyTaskMissingEventsDiscardDelay [no constraints]",
			"WARNING history.enableBestEffortDeleteTasksOnWorkflowUpdate [no constraints]",
			"WARNING history.maxInFlightUpdates [namespace=payments]",
			"FINDING system.secondaryVisibilityWritingMode [no constraints]",
			"WARNING history.alignMembershipChange [no constraints]",
		}},
		{"safe-all.yaml", "1.32", exitClean, nil},
		{"mixed.yaml", "1.32", exitFindings, append([]string{
			"FINDING matching.partitionScaler (field BacklogCap) [no constraints]",
			"WARNING history.enableBestEffortDeleteTasksOnWorkflowUpdate [no constraints]",
		}, mixedCommon...)},
		{"mixed.yaml", "1.30.0", exitFindings, append([]string{
			"WARNING history.enableBestEffortDeleteTasksOnWorkflowUpdate [no constraints]",
		}, mixedCommon...)},
		{"mixed.yaml", "1.29", exitFindings, mixedCommon},
	}
	for _, c := range cases {
		t.Run(c.file+"@"+c.release, func(t *testing.T) {
			contents, err := os.ReadFile(filepath.Join("testdata", c.file))
			if err != nil {
				t.Fatal(err)
			}
			findings, err := Check(contents, rel(t, c.release), rules(t))
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, f := range findings {
				label := "FINDING"
				if f.Warning {
					label = "WARNING"
				}
				got = append(got, fmt.Sprintf("%s %s [%s]", label, f.Key, f.Constraint))
			}
			want := append([]string(nil), c.want...)
			sort.Strings(got)
			sort.Strings(want)
			if strings.Join(got, "\n") != strings.Join(want, "\n") {
				t.Errorf("results differ\n got:\n  %s\nwant:\n  %s", strings.Join(got, "\n  "), strings.Join(want, "\n  "))
			}
			var out, errb bytes.Buffer
			if code := run([]string{"--release", c.release, filepath.Join("testdata", c.file)}, &out, &errb); code != c.code {
				t.Errorf("exit code %d, want %d\n%s", code, c.code, errb.String())
			}
		})
	}
}

// The commented-out blocks of every baseline file are dynamic configs that readers are told to turn
// on for some clusters (multi-cluster, dual visibility, partitions...). Each block, uncommented and
// added to the active part of its baseline file, must load and give no findings.
func TestBaselineCommentedBlocksAreClean(t *testing.T) {
	rs := rules(t)
	files, _ := filepath.Glob("../baseline/baseline-v*.yaml")
	startRe := regexp.MustCompile(`^# ?([A-Za-z]+\.[A-Za-z.]+):\s*$`)
	total := 0
	for _, f := range files {
		minor := regexp.MustCompile(`baseline-v(\d+\.\d+)\.yaml$`).FindStringSubmatch(f)[1]
		contents, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		lines := strings.Split(string(contents), "\n")
		for i := 0; i < len(lines); i++ {
			m := startRe.FindStringSubmatch(lines[i])
			if m == nil {
				continue
			}
			block := []string{strings.TrimPrefix(strings.TrimPrefix(lines[i], "#"), " ")}
			for i+1 < len(lines) && strings.HasPrefix(lines[i+1], "#   ") {
				i++
				block = append(block, strings.TrimPrefix(lines[i], "# "))
			}
			total++
			blockText := strings.Join(block, "\n") + "\n"
			// Add the block to the active file, unless the active file already sets the same key
			// (a key written twice stops the server loading the file); then check the block alone.
			doc := string(contents) + "\n" + blockText
			if regexp.MustCompile(`(?m)^` + regexp.QuoteMeta(m[1]) + `:`).MatchString(string(contents)) {
				doc = blockText
			}
			findings, err := Check([]byte(doc), rel(t, minor), rs)
			if err != nil {
				t.Errorf("%s: commented-out %s does not load: %v", f, m[1], err)
				continue
			}
			for _, fd := range findings {
				label := "finding"
				if fd.Warning {
					label = "warning"
				}
				t.Errorf("%s: commented-out %s gives a %s: %s [%s] = %s",
					f, m[1], label, fd.Key, fd.Constraint, fd.Value)
			}
		}
	}
	t.Logf("checked %d commented-out blocks", total)
	if total < 7*15 {
		t.Errorf("found only %d commented-out blocks in the baseline files; did their shape change?", total)
	}
}

// Bad input: paths that cannot be read, files the server cannot load, and files that set nothing.
// None of them may crash the tool or be reported as a clean dynamic config file.
func TestBadInput(t *testing.T) {
	dir := t.TempDir()
	binary := filepath.Join(dir, "binary.yaml")
	if err := os.WriteFile(binary, []byte{0, 1, 2, 'x'}, 0o600); err != nil {
		t.Fatal(err)
	}
	noRead := filepath.Join(dir, "no-read.yaml")
	if err := os.WriteFile(noRead, []byte("history.TaskDLQEnabled:\n  - value: false\n"), 0o000); err != nil {
		t.Fatal(err)
	}
	bad := func(name string) string { return filepath.Join("testdata", "bad-input", name) }
	const cannotLoad = "the server cannot load this file"
	const setsNothing = "sets no dynamic configs"
	cases := []struct {
		path       string
		code       int
		stderr     string
		stdout     string
		skipIfRoot bool
	}{
		{filepath.Join(dir, "missing.yaml"), exitError, "no such file or directory", "", false},
		{dir, exitError, "is a directory", "", false},
		{noRead, exitError, "permission denied", "", true},
		{binary, exitError, cannotLoad, "", false},
		{bad("broken-yaml.yaml"), exitError, cannotLoad, "", false},
		{bad("plain-text.yaml"), exitError, cannotLoad, "", false},
		{bad("top-level-list.yaml"), exitError, cannotLoad, "", false},
		{bad("tab-indent.yaml"), exitError, cannotLoad, "", false},
		{bad("unknown-constraint.yaml"), exitError, cannotLoad, "", false},
		{bad("duplicate-key.yaml"), exitError, cannotLoad, "", false},
		{bad("bare-value.yaml"), exitError, cannotLoad, "", false},
		{bad("empty.yaml"), exitClean, "", setsNothing, false},
		{bad("comments-only.yaml"), exitClean, "", setsNothing, false},
		{bad("key-without-entries.yaml"), exitClean, "", setsNothing, false},
	}
	for _, c := range cases {
		t.Run(filepath.Base(c.path), func(t *testing.T) {
			if c.skipIfRoot && os.Geteuid() == 0 {
				t.Skip("root can read any file")
			}
			var out, errb bytes.Buffer
			code := run([]string{"--release", "1.32", c.path}, &out, &errb)
			if code != c.code {
				t.Errorf("exit code %d, want %d\nstdout: %s\nstderr: %s", code, c.code, out.String(), errb.String())
			}
			if c.stderr != "" && !strings.Contains(errb.String(), c.stderr) {
				t.Errorf("stderr %q does not contain %q", errb.String(), c.stderr)
			}
			if c.stdout != "" && !strings.Contains(out.String(), c.stdout) {
				t.Errorf("stdout %q does not contain %q", out.String(), c.stdout)
			}
			if c.code == exitError && !strings.Contains(errb.String(), c.path) {
				t.Errorf("stderr does not name the file: %q", errb.String())
			}
		})
	}
	// A real dynamic config file never gets the "sets nothing" note.
	var out, errb bytes.Buffer
	run([]string{"--release", "1.32", filepath.Join("testdata", "mixed.yaml")}, &out, &errb)
	if strings.Contains(out.String(), setsNothing) {
		t.Errorf("mixed.yaml got the empty-file note")
	}
}

// One bad dynamic config file among several does not hide the findings of the others, and the exit
// code is the worst of all files.
func TestSeveralFiles(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing.yaml")
	unsafe := filepath.Join("testdata", "unsafe-all.yaml")
	safe := filepath.Join("testdata", "safe-all.yaml")
	cases := []struct {
		files []string
		code  int
	}{
		{[]string{missing, unsafe}, exitError},
		{[]string{unsafe, missing}, exitError},
		{[]string{safe, unsafe}, exitFindings},
		{[]string{safe, safe}, exitClean},
	}
	for _, c := range cases {
		var out, errb bytes.Buffer
		code := run(append([]string{"--release", "1.32"}, c.files...), &out, &errb)
		if code != c.code {
			t.Errorf("%v: exit code %d, want %d", c.files, code, c.code)
		}
		for _, f := range c.files {
			if f != missing && !strings.Contains(out.String(), f+" (server v1.32)") {
				t.Errorf("%v: no report for %s", c.files, f)
			}
		}
	}
}
