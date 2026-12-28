package tone_test

import (
	"testing"

	"github.com/leraniode/wondertone/space"
	"github.com/leraniode/wondertone/tone"
)

// sweep calls f for a grid of tones across Light, Hue, Vibrancy and Energy.
func sweep(f func(tone.Tone)) {
	for l := 2.0; l <= 98; l += 6 {
		for h := 0.0; h < 360; h += 15 {
			for v := 0.0; v <= 100; v += 20 {
				for e := 0.0; e <= 1.0001; e += 0.25 {
					f(tone.New(tone.Light(l), tone.Hue(h), tone.Vibrancy(v), tone.Energy(e)))
				}
			}
		}
	}
}

func TestEveryNamedMoodIsReachable(t *testing.T) {
	seen := map[string]bool{}
	sweep(func(c tone.Tone) { seen[c.DerivedMoodValue()] = true })
	for _, m := range space.MoodCentres() {
		if !seen[m.Name] {
			t.Errorf("no tone derives the mood %q", m.Name)
		}
	}
}

func TestMoodAxesStayInRange(t *testing.T) {
	sweep(func(c tone.Tone) {
		for name, v := range map[string]float64{
			"valence": c.ValenceValue(), "arousal": c.ArousalValue(), "dominance": c.DominanceValue(),
		} {
			if v < -1 || v > 1 {
				t.Fatalf("%s %.4f outside [-1, 1] for %s", name, v, c.Hex())
			}
		}
	})
}

func TestLightAndDarkMutedTonesDiffer(t *testing.T) {
	light := tone.New(tone.Light(75), tone.Hue(140), tone.Vibrancy(20))
	dark := tone.New(tone.Light(20), tone.Hue(140), tone.Vibrancy(20))
	if light.DominanceValue() >= dark.DominanceValue() {
		t.Errorf("dark muted should be more dominant: light %.3f, dark %.3f",
			light.DominanceValue(), dark.DominanceValue())
	}
	if light.DerivedMoodValue() == dark.DerivedMoodValue() {
		t.Errorf("light and dark muted tones both derive %q", light.DerivedMoodValue())
	}
}

func TestEnergyLowersArousal(t *testing.T) {
	full := tone.New(tone.Light(55), tone.Hue(25), tone.Vibrancy(100))
	low := full.WithEnergy(0.3)
	if low.ArousalValue() >= full.ArousalValue() {
		t.Errorf("lower Energy should lower arousal: full %.3f, low %.3f",
			full.ArousalValue(), low.ArousalValue())
	}
}
