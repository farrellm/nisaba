package mode

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/cbroglie/mustache"
)

func TestClimaxes(t *testing.T) {
	m := Mode{MaxClimaxes: 3}
	cases := []struct {
		candidates []string
		want       string
	}{
		{nil, "1"},
		{[]string{"2"}, "2"},
		{[]string{"", "3"}, "3"},
		{[]string{"0", "4", "-1", "two", "+2", "02"}, "1"},
	}
	for _, c := range cases {
		if got := m.Climaxes(c.candidates...); got != c.want {
			t.Errorf("Climaxes(%q) = %q, want %q", c.candidates, got, c.want)
		}
	}
	if (Mode{}).ValidClimaxes("1") {
		t.Error("a mode without a climax count accepted one")
	}
}

// TestClimaxModesRender checks every supported count renders a consecutively
// numbered beat list and the matching headings, with no leftover blanks.
func TestClimaxModesRender(t *testing.T) {
	for _, m := range All() {
		if slices.Contains(m.Keys, ClimaxesKey) != (m.MaxClimaxes > 0) {
			t.Errorf("%s: Keys and MaxClimaxes disagree about the climax count", m.Name)
		}
		for n := 1; n <= m.MaxClimaxes; n++ {
			out, err := mustache.Render(m.Template, m.RenderData(map[string]string{ClimaxesKey: strconv.Itoa(n)}))
			if err != nil {
				t.Fatalf("%s/%d: render: %v", m.Name, n, err)
			}
			want := []string{"one-scene, " + countWords[n] + "-act", "1. Inciting incident — "}
			if n == 1 {
				want = append(want, "2. Rising action — development", "3. Climax — the peak", "4. Falling action — de-escalation and aftermath", "Climax:")
			} else {
				for i := 1; i <= n; i++ {
					num := func(beat int) string { return strconv.Itoa(3*(i-1) + beat) }
					want = append(want,
						num(2)+". Rising action "+strconv.Itoa(i)+" — "+ordinalWords[i]+" development",
						num(3)+". Climax "+strconv.Itoa(i)+" — the "+ordinalWords[i]+" peak",
						num(4)+". Falling action "+strconv.Itoa(i)+" — de-escalation after the "+ordinalWords[i]+" climax",
						"Climax "+strconv.Itoa(i)+":")
				}
			}
			want = append(want, strconv.Itoa(3*n+2)+". Resolution — ")
			for _, s := range want {
				if !strings.Contains(out, s) {
					t.Errorf("%s/%d: missing %q", m.Name, n, s)
				}
			}
		}
	}
}
