package space

import (
	"math"
	"sort"
)

// --- Mood: Pleasure, Arousal, Dominance ---
//
// Mood follows the PAD model of colour emotion (Valdez & Mehrabian 1994).
// Their regressions, for standardized brightness B and saturation S:
//
//	Pleasure  = .69B + .22S
//	Arousal   = -.31B + .60S
//	Dominance = -.76B + .32S
//
// Wondertone centres its inputs to [-1, 1] the same way:
//
//	b = 2L - 1   L: OKLCH lightness [0, 1]
//	s = 2S - 1   S: effective saturation C/C_max [0, 1], after Energy
//
// and divides each equation by its largest possible value, so every axis
// reaches the full range [-1, 1]. Wondertone calls Pleasure "Valence".

const (
	// Pleasure (Valence) weights.
	wmValenceB = 0.69
	wmValenceS = 0.22

	// Arousal weights.
	wmArousalB = -0.31
	wmArousalS = 0.60

	// Dominance weights.
	wmDominanceB = -0.76
	wmDominanceS = 0.32

	// wmMoodTempWeight scales Temperature's part in the distance to a mood
	// centre. Temperature is what separates warm moods (playful, warm,
	// urgent) from cool ones (vivid, mystical). 0 ignores it.
	wmMoodTempWeight = 0.5
)

// Valence returns the pleasure axis of mood ∈ [-1, +1].
//
//	+1 = most pleasant (light, colourful)
//	-1 = least pleasant (dark, grey)
//
// l is OKLCH lightness [0, 1]; saturation is effective C/C_max [0, 1].
func Valence(l, saturation float64) float64 {
	return padAxis(wmValenceB, wmValenceS, l, saturation)
}

// Arousal returns the activation axis of mood ∈ [-1, +1].
//
//	+1 = most activated (vivid, darker)
//	-1 = calmest (grey, light)
//
// l is OKLCH lightness [0, 1]; saturation is effective C/C_max [0, 1].
func Arousal(l, saturation float64) float64 {
	return padAxis(wmArousalB, wmArousalS, l, saturation)
}

// Dominance returns the dominance axis of mood ∈ [-1, +1].
//
//	+1 = most commanding, heavy (dark, colourful)
//	-1 = most yielding, light (light, grey)
//
// l is OKLCH lightness [0, 1]; saturation is effective C/C_max [0, 1].
func Dominance(l, saturation float64) float64 {
	return padAxis(wmDominanceB, wmDominanceS, l, saturation)
}

// padAxis centres l and saturation to [-1, 1], weights them and normalises
// by the largest possible value so the result spans [-1, 1].
func padAxis(wb, ws, l, saturation float64) float64 {
	b := 2*Clamp(l, 0, 1) - 1
	s := 2*Clamp(saturation, 0, 1) - 1
	return Clamp((wb*b+ws*s)/(math.Abs(wb)+math.Abs(ws)), -1, 1)
}

// --- Named moods ---

// moodPrototype describes the tone a named mood stands for: its OKLCH
// lightness, effective saturation and temperature. These are first estimates,
// to be refined by measurement (the taste test in ROADMAP.md).
type moodPrototype struct {
	name       string
	l, s, temp float64
}

var moodPrototypes = []moodPrototype{
	{"vivid", 0.60, 0.95, 0.0},     // bright, full colour, not warm
	{"playful", 0.75, 0.85, 0.6},   // light, colourful, warm
	{"urgent", 0.45, 0.95, 0.6},    // mid-dark, full colour, warm (alarm red)
	{"warm", 0.70, 0.55, 0.7},      // light-mid, moderate colour, warm
	{"focused", 0.50, 0.55, 0.0},   // mid everything
	{"mystical", 0.30, 0.60, -0.6}, // dark, coloured, cool (violet, indigo)
	{"airy", 0.90, 0.20, 0.0},      // very light, near grey
	{"calm", 0.70, 0.25, 0.0},      // light, muted
	{"deep", 0.20, 0.30, 0.0},      // dark, muted
}

// MoodCentre is the position of a named mood in mood space.
type MoodCentre struct {
	Name        string
	Valence     float64
	Arousal     float64
	Dominance   float64
	Temperature float64
}

var moodCentres = buildMoodCentres()

func buildMoodCentres() []MoodCentre {
	out := make([]MoodCentre, len(moodPrototypes))
	for i, p := range moodPrototypes {
		out[i] = MoodCentre{
			Name:        p.name,
			Valence:     Valence(p.l, p.s),
			Arousal:     Arousal(p.l, p.s),
			Dominance:   Dominance(p.l, p.s),
			Temperature: p.temp,
		}
	}
	return out
}

// MoodCentres returns the named moods and their centres, sorted by name.
func MoodCentres() []MoodCentre {
	out := make([]MoodCentre, len(moodCentres))
	copy(out, moodCentres)
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// DerivedMood returns the named mood whose centre is nearest to the given
// point in mood space. Distance is Euclidean over valence, arousal and
// dominance, plus temperature scaled by a tunable weight. Ties go to the
// name that sorts first.
//
// Each mood is a zone around its centre, not a fixed threshold, and adding a
// mood means adding one centre.
func DerivedMood(valence, arousal, dominance, temperature float64) string {
	best, bestD := "", math.Inf(1)
	for _, c := range moodCentres {
		dv := valence - c.Valence
		da := arousal - c.Arousal
		dd := dominance - c.Dominance
		dt := temperature - c.Temperature
		d := dv*dv + da*da + dd*dd + wmMoodTempWeight*dt*dt
		if d < bestD || (d == bestD && c.Name < best) {
			best, bestD = c.Name, d
		}
	}
	return best
}
