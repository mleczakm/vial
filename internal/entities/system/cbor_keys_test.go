package system

import (
	"reflect"
	"strconv"
	"strings"
	"testing"
)

// cborKeys returns the numeric cbor keys (keyasint) used by t's fields.
func cborKeys(t reflect.Type) map[int][]string {
	keys := map[int][]string{}
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		tag := f.Tag.Get("cbor")
		if tag == "" || tag == "-" {
			continue
		}
		name, opts, _ := strings.Cut(tag, ",")
		if !strings.Contains(opts, "keyasint") {
			continue
		}
		if n, err := strconv.Atoi(name); err == nil {
			keys[n] = append(keys[n], f.Name)
		}
	}
	return keys
}

// Two fields sharing a cbor key silently corrupt the wire format. Upstream PRs are written
// against different snapshots of these structs, so a merge can introduce a collision.
// Vial's own fields use keys from 100 up.
func TestCborKeysAreUnique(t *testing.T) {
	for _, v := range []any{Stats{}, Info{}, Details{}, FsStats{}, GPUData{}, NetIoStats{}, ZfsPool{}, WiFi{}} {
		typ := reflect.TypeOf(v)
		for key, fields := range cborKeys(typ) {
			if len(fields) > 1 {
				t.Errorf("%s: cbor key %d is used by %v", typ.Name(), key, fields)
			}
		}
	}
}
