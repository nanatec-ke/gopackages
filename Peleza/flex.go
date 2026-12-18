package peleza

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// FlexBool is a boolean that tolerates the several shapes Peleza/providers use
// for truthy values: JSON true/false, the numbers 1/0, and the strings
// "true"/"false"/"1"/"0". It unmarshals all of them; its zero value is false.
type FlexBool bool

// UnmarshalJSON implements json.Unmarshaler.
func (b *FlexBool) UnmarshalJSON(data []byte) error {
	s := strings.TrimSpace(string(data))
	if s == "" || s == "null" {
		*b = false
		return nil
	}
	if len(s) >= 2 && s[0] == '"' {
		if uq, err := strconv.Unquote(s); err == nil {
			s = uq
		}
	}
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "true", "1":
		*b = true
		return nil
	case "false", "0", "":
		*b = false
		return nil
	}
	if n, err := strconv.ParseFloat(s, 64); err == nil {
		*b = FlexBool(n != 0)
		return nil
	}
	var raw bool
	if err := json.Unmarshal(data, &raw); err == nil {
		*b = FlexBool(raw)
		return nil
	}
	return fmt.Errorf("FlexBool: cannot parse %q", s)
}

// Bool returns the underlying bool.
func (b FlexBool) Bool() bool { return bool(b) }
