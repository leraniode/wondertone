package tone

import "github.com/leraniode/wondertone/space"

// IsLight reports whether the Tone is perceptually light (Light > 50).
func (t Tone) IsLight() bool { return t.light > 50 }

// IsDark reports whether the Tone is perceptually dark (Light <= 50).
func (t Tone) IsDark() bool { return t.light <= 50 }

// Temperature returns "warm", "cool", or "neutral".
// Upgraded in v0.2: uses WonderMath continuous formula instead of hue-range
// lookup — chroma and lightness now modulate the reading.
func (t Tone) Temperature() string {
	tv := space.TemperatureValue(t.hue, t.c, t.l)
	return space.TemperatureLabel(tv)
}

// TemperatureScalar returns the continuous warm↔cool value T ∈ [-1, +1].
// +1 = maximally warm, -1 = maximally cool, 0 = neutral.
// More precise than Temperature() which returns a label.
func (t Tone) TemperatureScalar() float64 {
	return space.TemperatureValue(t.hue, t.c, t.l)
}

// moodSaturation is the saturation mood is read from: effective chroma
// (after Energy) as a fraction of the gamut maximum, so Energy acts on mood
// through saturation.
func (t Tone) moodSaturation() float64 {
	return space.NormalizedSaturation(t.EffectiveC(), t.l, t.hue)
}

// DerivedMoodValue returns the mathematically derived mood: the named mood
// whose centre is nearest in (valence, arousal, dominance, temperature).
// It is independent of the stored Mood() tag; Mood() is the display label,
// and a manual tag takes precedence there.
func (t Tone) DerivedMoodValue() string {
	s := t.moodSaturation()
	return space.DerivedMood(
		space.Valence(t.l, s),
		space.Arousal(t.l, s),
		space.Dominance(t.l, s),
		space.TemperatureValue(t.hue, t.c, t.l),
	)
}

// ValenceValue returns how pleasant this tone feels ∈ [-1, +1].
// +1 = pleasant (light, colourful). -1 = unpleasant (dark, grey).
func (t Tone) ValenceValue() float64 {
	return space.Valence(t.l, t.moodSaturation())
}

// ArousalValue returns how activated this tone feels ∈ [-1, +1].
// +1 = activated (vivid, energetic). -1 = calm (grey, quiet).
func (t Tone) ArousalValue() float64 {
	return space.Arousal(t.l, t.moodSaturation())
}

// DominanceValue returns how commanding this tone feels ∈ [-1, +1].
// +1 = heavy, commanding (dark, colourful). -1 = light, yielding (light, grey).
func (t Tone) DominanceValue() float64 {
	return space.Dominance(t.l, t.moodSaturation())
}
