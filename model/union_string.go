package model

import (
	"bytes"
	"encoding/json"
	"strconv"
)

// UnionString holds a YANG union leaf that accepts both numbers and strings
// (for example a uint32 or a variable expression). It is kept as text and
// encoded as a JSON number when it is a plain unsigned integer.
type UnionString string

func NewUnionString(s *string) *UnionString {
	if s == nil {
		return nil
	}
	u := UnionString(*s)
	return &u
}

func (u *UnionString) Ptr() *string {
	if u == nil {
		return nil
	}
	s := string(*u)
	return &s
}

func (u UnionString) MarshalJSON() ([]byte, error) {
	s := string(u)
	if n, err := strconv.ParseUint(s, 10, 64); err == nil && strconv.FormatUint(n, 10) == s {
		return []byte(s), nil
	}
	return json.Marshal(s)
}

func (u *UnionString) UnmarshalJSON(b []byte) error {
	b = bytes.TrimSpace(b)
	if len(b) > 0 && b[0] == '"' {
		var s string
		if err := json.Unmarshal(b, &s); err != nil {
			return err
		}
		*u = UnionString(s)
		return nil
	}
	var n json.Number
	if err := json.Unmarshal(b, &n); err != nil {
		return err
	}
	*u = UnionString(n)
	return nil
}
