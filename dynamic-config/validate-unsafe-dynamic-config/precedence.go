package main

import (
	"strings"

	"go.temporal.io/server/common/dynamicconfig"
)

// Which constraint shapes the server can ever match for a key depends on the key's precedence
// (the prec lists in common/dynamicconfig/setting_gen.go). An entry with any other shape loads with
// a warning and is never used, so it is not a finding.
//
// The registry is not exported, so the precedence is read by asking the server's own loader: it
// warns "constraint ... isn't valid" for a constraint the key's precedence does not allow, and
// "unregistered key" for a key it does not know.

type precedence int

const (
	precUnknown precedence = iota
	precGlobal
	precNamespace
	precNamespaceID
	precTaskQueue
	precShardID
	precTaskType
	precDestination
	precChasmTaskType
)

var precCache = map[string]precedence{}

// probe reports (known key, constraint allowed).
func probe(key, constraint string) (bool, bool) {
	var lr dynamicconfig.YamlLoader
	lr.LoadValue(dynamicconfig.MakeKey(key), []byte("- constraints: {"+constraint+": x}\n  value: x\n"))
	for _, w := range lr.Warnings {
		msg := w.Error()
		if strings.Contains(msg, "unregistered key") {
			return false, false
		}
		if strings.Contains(msg, "isn't valid") {
			return true, false
		}
	}
	return true, true
}

func precedenceOf(key string) precedence {
	k := strings.ToLower(key)
	if p, ok := precCache[k]; ok {
		return p
	}
	p := precGlobal
	known, nsOK := probe(key, "namespace")
	switch {
	case !known:
		p = precUnknown
	case nsOK:
		if _, ok := probe(key, "taskQueueName"); ok {
			p = precTaskQueue
		} else if _, ok := probe(key, "destination"); ok {
			p = precDestination
		} else {
			p = precNamespace
		}
	default:
		for _, c := range []struct {
			name string
			p    precedence
		}{
			{"namespaceID", precNamespaceID},
			{"shardID", precShardID},
			{"historyTaskType", precTaskType},
			{"chasmTaskType", precChasmTaskType},
		} {
			if _, ok := probe(key, c.name); ok {
				p = c.p
				break
			}
		}
	}
	precCache[k] = p
	return p
}

// usable reports whether the server can ever match an entry with these constraints.
func usable(key string, c dynamicconfig.Constraints) bool {
	type shape struct{ ns, nsID, tq, tqt, shard, tt, dest, chasm bool }
	s := shape{
		c.Namespace != "", c.NamespaceID != "", c.TaskQueueName != "", c.TaskQueueType != 0,
		c.ShardID != 0, c.TaskType != 0, c.Destination != "", c.ChasmTaskType != "",
	}
	none := shape{}
	var allowed []shape
	switch precedenceOf(key) {
	case precUnknown:
		return true
	case precGlobal:
		allowed = []shape{none}
	case precNamespace:
		allowed = []shape{{ns: true}, none}
	case precNamespaceID:
		allowed = []shape{{nsID: true}, none}
	case precTaskQueue:
		allowed = []shape{{ns: true, tq: true, tqt: true}, {ns: true, tq: true}, {tq: true}, {ns: true}, none}
	case precShardID:
		allowed = []shape{{shard: true}, none}
	case precTaskType:
		allowed = []shape{{tt: true}, none}
	case precDestination:
		allowed = []shape{{ns: true, dest: true}, {dest: true}, {ns: true}, none}
	case precChasmTaskType:
		allowed = []shape{{chasm: true}, none}
	}
	for _, a := range allowed {
		if a == s {
			return true
		}
	}
	return false
}
