package space

import (
	"math"
	"testing"
)

// --- CorrectedHue ---

func TestCorrectedHueBlueRegionShiftsAwayFromPurple(t *testing.T) {
	// A vivid blue at H=250 should shift slightly away from purple (negative A)
	h := 250.0
	c := 0.20
	l := 0.5
	h2 := CorrectedHue(h, c, l)
	if h2 >= h {
		t.Errorf("expected blue hue to shift below 250°, got %.4f (original %.4f)", h2, h)
	}
}

func TestCorrectedHueGreyIsUnchanged(t *testing.T) {
	// Achromatic (C=0) should never be corrected
	h := CorrectedHue(250, 0, 0.5)
	if math.Abs(h-250) > 1e-6 {
		t.Errorf("grey hue should not be corrected, got %.6f", h)
	}
}

func TestCorrectedHueFarFromBlueIsUnchanged(t *testing.T) {
	// Green (H=142) is far from the correction zone — should be nearly unchanged
	h := CorrectedHue(142, 0.25, 0.6)
	if math.Abs(h-142) > 0.5 {
		t.Errorf("green hue should be nearly unchanged, got %.4f", h)
	}
}

func TestCorrectedHueWrapsCorrectly(t *testing.T) {
	// Result must always be in [0, 360)
	for _, h := range []float64{0, 90, 180, 250, 359} {
		result := CorrectedHue(h, 0.2, 0.5)
		if result < 0 || result >= 360 {
			t.Errorf("CorrectedHue(%v) = %.4f, not in [0,360)", h, result)
		}
	}
}

// --- PerceivedChroma ---

func TestPerceivedChromaZeroVibrancyIsZero(t *testing.T) {
	c := PerceivedChroma(0, 0.5, 142)
	if c != 0 {
		t.Errorf("V=0 should give C=0, got %.6f", c)
	}
}

func TestPerceivedChromaIsLessThanRawForYellow(t *testing.T) {
	// Yellow (H≈60) has k(H) < 1 — should produce less chroma than linear
	cWonder := PerceivedChroma(80, 0.7, 60)
	maxC := MaxChromaForLH(0.7, 60)
	cLinear := maxC * 0.80
	if cWonder >= cLinear {
		t.Errorf("yellow V=80: WonderMath (%.6f) should be < linear (%.6f)", cWonder, cLinear)
	}
}

func TestPerceivedChromaIsMoreThanRawForBlue(t *testing.T) {
	// Blue (H≈240) has k(H) > 1 — should produce more chroma than linear
	cWonder := PerceivedChroma(80, 0.5, 240)
	maxC := MaxChromaForLH(0.5, 240)
	cLinear := maxC * 0.80
	if cWonder <= cLinear {
		t.Errorf("blue V=80: WonderMath (%.6f) should be > linear (%.6f)", cWonder, cLinear)
	}
}

func TestPerceivedChromaNeverExceedsGamut(t *testing.T) {
	// k(H) > 1 for blues; the result must still stay within C_max.
	for h := 0.0; h < 360; h += 5 {
		for _, l := range []float64{0.2, 0.5, 0.8} {
			cMax := MaxChromaForLH(l, h)
			for v := 0.0; v <= 100; v += 10 {
				if c := PerceivedChroma(v, l, h); c > cMax+1e-12 {
					t.Fatalf("H=%.0f L=%.1f V=%.0f: C=%.6f > C_max=%.6f", h, l, v, c, cMax)
				}
			}
		}
	}
}

func TestPerceivedChromaFullVibrancyIsGamutMax(t *testing.T) {
	// For hues with k(H) >= 1, Vibrancy 100 is exactly the gamut maximum.
	cMax := MaxChromaForLH(0.5, 240)
	if c := PerceivedChroma(100, 0.5, 240); math.Abs(c-cMax) > 1e-12 {
		t.Errorf("blue V=100: C=%.6f, want C_max=%.6f", c, cMax)
	}
}

// --- EffectiveChroma ---

func TestEffectiveChromaFullEnergyIsUnchanged(t *testing.T) {
	c := EffectiveChroma(0.20, 1.0)
	if math.Abs(c-0.20) > 1e-9 {
		t.Errorf("E=1 should return original chroma, got %.9f", c)
	}
}

func TestEffectiveChromaZeroEnergyIsZero(t *testing.T) {
	c := EffectiveChroma(0.20, 0.0)
	if c != 0 {
		t.Errorf("E=0 should return 0, got %.6f", c)
	}
}

func TestEffectiveChromaHalfEnergyKeeps62Percent(t *testing.T) {
	// γ=0.7: E=0.5 keeps 0.5^0.7 ≈ 61.6% of the chroma, more than linear 50%.
	c := EffectiveChroma(0.20, 0.5)
	if math.Abs(c/0.20-math.Pow(0.5, 0.7)) > 1e-9 || c <= 0.10 {
		t.Errorf("E=0.5 should keep ~61.6%% of chroma, got %.4f", c/0.20)
	}
}

// --- EffectiveLightness ---

func TestEffectiveLightnessOnlyDims(t *testing.T) {
	// Low Energy dims; no Energy brightens. 0.04*(0-1) = -0.04 at E=0.
	for e := 0.0; e <= 1.0001; e += 0.1 {
		if l := EffectiveLightness(0.5, e); l > 0.5 {
			t.Errorf("E=%.1f brightened: %.6f > 0.5", e, l)
		}
	}
	if l := EffectiveLightness(0.5, 0.0); math.Abs(l-0.46) > 1e-9 {
		t.Errorf("E=0 should dim by 0.04, got %.6f", l)
	}
}

func TestEffectiveLightnessFullEnergyIsNearOriginal(t *testing.T) {
	l := EffectiveLightness(0.6, 1.0)
	if math.Abs(l-0.6) > 1e-9 {
		t.Errorf("E=1 should give original lightness, got %.9f", l)
	}
}

func TestEffectiveLightnessClampedToUnit(t *testing.T) {
	l := EffectiveLightness(0.0, 0.0)
	if l < 0 {
		t.Errorf("lightness should not go below 0, got %.6f", l)
	}
	l2 := EffectiveLightness(1.0, 1.0)
	if l2 > 1 {
		t.Errorf("lightness should not exceed 1, got %.6f", l2)
	}
}

// --- TemperatureValue ---

func TestTemperatureValueRedIsWarm(t *testing.T) {
	tv := TemperatureValue(10, 0.20, 0.6)
	if tv <= 0 {
		t.Errorf("red/orange hue should be warm (T>0), got %.4f", tv)
	}
}

func TestTemperatureValueBlueIsCool(t *testing.T) {
	tv := TemperatureValue(240, 0.18, 0.5)
	if tv >= 0 {
		t.Errorf("blue hue should be cool (T<0), got %.4f", tv)
	}
}

func TestTemperatureValueGreyIsNeutralAtAnyHue(t *testing.T) {
	// A grey keeps a stored hue, but has no colour to be warm or cool with.
	for h := 0.0; h < 360; h += 15 {
		for _, l := range []float64{0.1, 0.5, 0.9} {
			if tv := TemperatureValue(h, 0, l); tv != 0 {
				t.Errorf("grey at H=%.0f L=%.1f: T=%.4f, want 0", h, l, tv)
			}
		}
	}
}

func TestTemperatureValueVividReadsStronger(t *testing.T) {
	// More vivid = more definitely warm or cool, in both directions.
	l := 0.6
	for _, h := range []float64{40, 250} {
		cMax := MaxChromaForLH(l, h)
		dull := TemperatureValue(h, 0.3*cMax, l)
		vivid := TemperatureValue(h, cMax, l)
		if math.Abs(vivid) <= math.Abs(dull) {
			t.Errorf("H=%.0f: vivid T=%.3f should be further from 0 than dull T=%.3f", h, vivid, dull)
		}
	}
}

func TestTemperatureValueInRange(t *testing.T) {
	for h := 0.0; h < 360; h += 15 {
		tv := TemperatureValue(h, 0.20, 0.5)
		if tv < -1 || tv > 1 {
			t.Errorf("TemperatureValue(%.0f) = %.4f out of [-1,1]", h, tv)
		}
	}
}

// --- Mood: Valence, Arousal, Dominance ---

func TestMoodAxesSpanFullRange(t *testing.T) {
	axes := map[string]func(l, s float64) float64{
		"Valence": Valence, "Arousal": Arousal, "Dominance": Dominance,
	}
	for name, f := range axes {
		lo, hi := math.Inf(1), math.Inf(-1)
		for l := 0.0; l <= 1.0001; l += 0.05 {
			for s := 0.0; s <= 1.0001; s += 0.05 {
				v := f(l, s)
				if v < -1 || v > 1 {
					t.Fatalf("%s(%.2f, %.2f) = %.4f, outside [-1, 1]", name, l, s, v)
				}
				lo, hi = math.Min(lo, v), math.Max(hi, v)
			}
		}
		if lo > -0.999 || hi < 0.999 {
			t.Errorf("%s spans [%.3f, %.3f], want [-1, 1]", name, lo, hi)
		}
	}
}

func TestValenceLightColourfulIsPositive(t *testing.T) {
	if v := Valence(0.85, 0.7); v <= 0.3 {
		t.Errorf("light colourful tone should have clearly positive valence, got %.4f", v)
	}
	if v := Valence(0.1, 0.1); v >= -0.5 {
		t.Errorf("dark grey tone should have clearly negative valence, got %.4f", v)
	}
}

func TestArousalFollowsSaturation(t *testing.T) {
	if a := Arousal(0.5, 0.95); a <= 0.4 {
		t.Errorf("vivid tone should have high arousal, got %.4f", a)
	}
	if a := Arousal(0.5, 0.05); a >= -0.4 {
		t.Errorf("grey tone should have low arousal, got %.4f", a)
	}
	// Valdez & Mehrabian: brightness lowers arousal.
	if Arousal(0.8, 0.5) >= Arousal(0.3, 0.5) {
		t.Error("at equal saturation, a lighter tone should be less arousing")
	}
}

func TestDominanceSeparatesLightAndDarkMuted(t *testing.T) {
	light, dark := Dominance(0.8, 0.2), Dominance(0.2, 0.2)
	if light >= 0 || dark <= 0 {
		t.Errorf("light muted should yield (D<0), dark muted should command (D>0); got %.3f, %.3f", light, dark)
	}
}

// --- DerivedMood ---

func TestDerivedMoodReturnsEachCentre(t *testing.T) {
	for _, c := range MoodCentres() {
		if got := DerivedMood(c.Valence, c.Arousal, c.Dominance, c.Temperature); got != c.Name {
			t.Errorf("at the %q centre, DerivedMood = %q", c.Name, got)
		}
	}
}

func TestDerivedMoodTemperatureSeparatesWarmAndCool(t *testing.T) {
	// A light, vivid tone: playful when warm, vivid when cool.
	l, s := 0.7, 0.9
	p, a, d := Valence(l, s), Arousal(l, s), Dominance(l, s)
	if m := DerivedMood(p, a, d, 0.7); m != "playful" {
		t.Errorf("warm light vivid tone: got %q, want playful", m)
	}
	if m := DerivedMood(p, a, d, -0.5); m != "vivid" {
		t.Errorf("cool light vivid tone: got %q, want vivid", m)
	}
}

func TestDerivedMoodNeverEmpty(t *testing.T) {
	for val := -1.0; val <= 1.0; val += 0.25 {
		for aro := -1.0; aro <= 1.0; aro += 0.25 {
			for dom := -1.0; dom <= 1.0; dom += 0.5 {
				for tv := -1.0; tv <= 1.0; tv += 0.5 {
					if DerivedMood(val, aro, dom, tv) == "" {
						t.Fatalf("DerivedMood(%.2f, %.2f, %.2f, %.2f) returned empty", val, aro, dom, tv)
					}
				}
			}
		}
	}
}

func TestMoodCentresSortedAndComplete(t *testing.T) {
	cs := MoodCentres()
	if len(cs) != 9 {
		t.Fatalf("want 9 mood centres, got %d", len(cs))
	}
	for i := 1; i < len(cs); i++ {
		if cs[i-1].Name >= cs[i].Name {
			t.Errorf("MoodCentres not sorted: %q before %q", cs[i-1].Name, cs[i].Name)
		}
	}
}
