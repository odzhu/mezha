//go:build cgo

package app

import (
	"encoding/json"
	"reflect"
	"testing"

	msb "github.com/superradcompany/microsandbox/sdk/go"
)

func TestNamedVolumeNames(t *testing.T) {
	var config msb.SandboxConfigInspection
	data := `{"kind":"local","spec":{"mounts":[
		{"type":"named","name":"z-state"},
		{"type":"bind","name":"ignored"},
		{"type":"NAMED","name":"a-cache"},
		{"type":"named","name":""},
		{"type":"named","name":42}
	]}}`
	if err := json.Unmarshal([]byte(data), &config); err != nil {
		t.Fatal(err)
	}
	got := namedVolumeNames(config.Spec.Mounts)
	want := []string{"a-cache", "z-state"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("namedVolumeNames() = %v, want %v", got, want)
	}
}
