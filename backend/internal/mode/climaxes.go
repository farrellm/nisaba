package mode

import "strconv"

// ClimaxesKey is the attribute holding a block's climax count, as a decimal
// string. Being an ordinary attribute, it carries from block to document to the
// next block like any other.
const ClimaxesKey = "climaxes"

// countWords and ordinalWords spell out climax counts and positions, indexed
// from 1. Their length bounds every mode's MaxClimaxes.
var (
	countWords   = [...]string{"", "one", "two", "three"}
	ordinalWords = [...]string{"", "first", "second", "third"}
)

// ValidClimaxes reports whether v is a climax count this mode supports.
func (m Mode) ValidClimaxes(v string) bool {
	n, err := strconv.Atoi(v)
	return err == nil && n >= 1 && n <= m.MaxClimaxes && strconv.Itoa(n) == v
}

// Climaxes returns the first candidate that is a valid count for this mode, or
// "1" when none is.
func (m Mode) Climaxes(candidates ...string) string {
	for _, v := range candidates {
		if m.ValidClimaxes(v) {
			return v
		}
	}
	return "1"
}

// RenderData returns the mustache context for the mode's template: the block's
// attributes plus, for modes with a climax count, the derived values the
// template needs because mustache can neither count nor do arithmetic:
//
//   - act_count: the count in words ("two")
//   - acts: one entry per climax, with the beat numbers rising/climax/falling,
//     and suffix (" 2") and ordinal ("second"), both empty for a single climax
//   - resolution: the closing beat's number
func (m Mode) RenderData(attrs map[string]string) map[string]any {
	data := make(map[string]any, len(attrs)+3)
	for k, v := range attrs {
		data[k] = v
	}
	if m.MaxClimaxes == 0 {
		return data
	}

	n, _ := strconv.Atoi(m.Climaxes(attrs[ClimaxesKey])) // always valid
	acts := make([]map[string]any, n)
	for i := range acts {
		act := map[string]any{
			"rising": 3*i + 2, "climax": 3*i + 3, "falling": 3*i + 4, // beat 1 is the inciting incident
			"suffix": "", "ordinal": "",
		}
		if n > 1 {
			act["suffix"] = " " + strconv.Itoa(i+1)
			act["ordinal"] = ordinalWords[i+1]
		}
		acts[i] = act
	}
	data["act_count"] = countWords[n]
	data["acts"] = acts
	data["resolution"] = 3*n + 2
	return data
}
