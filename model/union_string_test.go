package model

import (
	"encoding/json"
	"testing"
)

func TestUnionStringRoundTrip(t *testing.T) {
	for in, out := range map[string]string{
		`{"replicas":3}`:      `{"replicas":3}`,
		`{"replicas":"${X}"}`: `{"replicas":"${X}"}`,
		`{"replicas":"3"}`:    `{"replicas":3}`,
		`{"replicas":"007"}`:  `{"replicas":"007"}`,
		`{}`:                  `{}`,
	} {
		var v struct {
			R *UnionString `json:"replicas,omitempty"`
		}
		if err := json.Unmarshal([]byte(in), &v); err != nil {
			t.Fatalf("%s: %v", in, err)
		}
		b, _ := json.Marshal(v)
		if string(b) != out {
			t.Errorf("%s: got %s, want %s", in, b, out)
		}
	}
}
