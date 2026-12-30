// Package space is Wondertone's perceptual colour math layer known as WonderMath.
//
// This is the layer above OKLCH. It adds expressive dimensions OKLCH does not
// have (Energy, Temperature, Mood) and a few perceptual adjustments.
//
// All functions are pure — no side effects, no state. Constants are tunable.
// See docs for the research behind each formula.
//
// WonderMath pipeline (in order of application):
//
//  1. PerceivedChroma     — Vibrancy → chroma, with hue factor k(H)
//  2. EffectiveChroma     — Energy scales chroma by E^γ
//  3. EffectiveLightness  — low Energy dims slightly
//  4. TemperatureValue    — continuous warm↔cool scalar
//  5. Valence, Arousal,   — mood as a 3D vector (PAD), in mood.go
//     Dominance
//  6. DerivedMood         — nearest named mood centre, in mood.go
package space

import "math"

// --- WonderMath constants ---
// These are the tunable parameters. Change here to affect all math globally.

const (
	// Hue correction — used only by the deprecated CorrectedHue
	wmHueCorrH0 = 250.0 // centre of problematic hue region (blue-purple)
	wmHueCorrW  = 30.0  // half-width of Gaussian correction in degrees
	wmHueCorrA  = -3.0  // peak correction magnitude, degrees (negative = shift away from purple)

	// Vibrancy → chroma
	wmVibrancyAlpha = 0.9 // power law exponent on V — shapes low-V perception

	// Energy
	wmEnergyGamma  = 0.7  // tuned exponent: chroma × E^γ (not Stevens' 1.7 for saturation)
	wmEnergyLambda = 0.04 // dimming coefficient: lightness drops by up to 0.04 at Energy 0

	// Temperature
	wmTempHWarm  = 50.0 // warm hue axis centre (covers red-orange)
	wmTempWH     = 0.9  // weight: hue cosine (dominant)
	wmTempWL     = 0.1  // weight: lightness shift (lighter = slightly warmer)
	wmTempSatExp = 0.5  // saturation exponent: √S keeps mid-saturation tones clearly warm or cool

	// Mood constants live in mood.go.
)

// --- k(H): perceptual hue weight table ---
// Used by PerceivedChroma — how much chroma each hue needs to appear equally vivid.
// Values < 1.0: hue appears stronger than its chroma suggests (reduce it).
// Values > 1.0: hue appears weaker than its chroma suggests (boost it).
//
// Control points: [hue_degrees, k_value]
// Interpolated linearly between points.
//
// Initial estimates derived from known perceptual properties:
//   - Yellow (~60°) is naturally very vivid — reduce slightly
//   - Green (~142°) is neutral — keep near 1.0
//   - Blue (~240°) appears weaker perceptually — boost
//   - Red (~0°/360°) is vivid — reduce slightly
var kHueControlPoints = [][2]float64{
	{0, 0.90},   // red — vivid, slight reduction
	{30, 0.92},  // orange
	{60, 0.85},  // yellow — strongest hue, needs most reduction
	{90, 0.95},  // yellow-green
	{120, 0.98}, // green — near neutral
	{150, 1.00}, // cyan-green — neutral reference
	{180, 1.02}, // cyan
	{210, 1.05}, // blue-cyan
	{240, 1.10}, // blue — appears weaker, boost
	{270, 1.08}, // blue-purple
	{300, 0.95}, // magenta
	{330, 0.92}, // red-magenta
	{360, 0.90}, // red (wraps)
}

// kHue returns the perceptual hue weight k(H) for a given hue angle.
// Interpolated linearly between control points.
func kHue(h float64) float64 {
	h = NormalizeHue(h)
	pts := kHueControlPoints

	// Find surrounding control points
	for i := 0; i < len(pts)-1; i++ {
		h0, k0 := pts[i][0], pts[i][1]
		h1, k1 := pts[i+1][0], pts[i+1][1]
		if h >= h0 && h <= h1 {
			t := (h - h0) / (h1 - h0)
			return k0 + t*(k1-k0)
		}
	}
	return 1.0
}

// CorrectedHue nudges vivid hues near 250° by up to -3°.
//
// Deprecated: Wondertone no longer applies this at render time. The purple
// drift it targeted is a CIELAB/LCH defect; Oklab was designed to be
// hue-linear near blue. Applied on render but not undone on parse, it broke
// hex round-trips: #0000ff came back as #014abe. Kept so existing callers
// still compile; it will be removed before v1.
//
// Formula:
//
//	H' = wrap360(H + A * exp(-(H-H0)² / (2w²)) * (C / C_max))
func CorrectedHue(h, c, l float64) float64 {
	cMax := MaxChromaForLH(l, h)
	if cMax <= 0 {
		return h
	}
	chromaWeight := c / cMax
	gaussian := math.Exp(-math.Pow(h-wmHueCorrH0, 2) / (2 * wmHueCorrW * wmHueCorrW))
	delta := wmHueCorrA * gaussian * chromaWeight
	result := math.Mod(h+delta, 360)
	if result < 0 {
		result += 360
	}
	// Ensure strict [0, 360) — floating point can land exactly on 360
	if result >= 360 {
		result -= 360
	}
	return result
}

// PerceivedChroma converts Vibrancy [0–100] to raw OKLCH chroma C:
//
//	C = C_max * min(1, (V/100)^α * k(H))
//
// k(H) weights each hue so Vibrancy reads alike across hues. The result never
// exceeds the gamut maximum C_max: a hue with k(H) > 1 (blues) reaches C_max
// before Vibrancy 100, and stays there above it.
//
// Energy is NOT applied here — it is applied separately in EffectiveChroma.
// This is the stored chroma value: what the tone IS, not how it renders.
func PerceivedChroma(vibrancy, l, h float64) float64 {
	cMax := MaxChromaForLH(l, h)
	if cMax <= 0 {
		return 0
	}
	v := Clamp(vibrancy/100.0, 0, 1)
	return cMax * math.Min(1, math.Pow(v, wmVibrancyAlpha)*kHue(h))
}

// EffectiveChroma scales chroma by Energy.
//
// Formula:
//
//	C_effective = C_base * E^γ    γ = 0.7
//
// γ is a tuned value, not a measured one: Energy 0.5 keeps 0.5^0.7 ≈ 62% of
// the chroma, where linear scaling would keep 50%. (Stevens' power-law
// exponent for saturation is 1.7, so this is not Stevens' law.) Whether 62%
// reads as "half as alive" is for the taste test to measure.
func EffectiveChroma(c, energy float64) float64 {
	if energy <= 0 {
		return 0
	}
	if energy >= 1 {
		return c
	}
	return c * math.Pow(energy, wmEnergyGamma)
}

// EffectiveLightness dims low-Energy tones slightly, so they recede.
//
// Formula:
//
//	L_effective = L + λ * (E^γ - 1)    λ = 0.04
//
// It never brightens: Energy 1 leaves L unchanged, Energy 0.5 lowers it by
// about 0.015, and Energy 0 by 0.04. The stored Light never changes; only
// the rendered colour does.
func EffectiveLightness(l, energy float64) float64 {
	glow := wmEnergyLambda * (math.Pow(Clamp(energy, 0, 1), wmEnergyGamma) - 1)
	return Clamp(l+glow, 0, 1)
}

// TemperatureValue returns a continuous warm↔cool scalar T ∈ [-1, +1].
//
//	+1.0 = maximally warm (vivid red-orange)
//	 0.0 = neutral
//	-1.0 = maximally cool (vivid blue-cyan)
//
// Formula:
//
//	S   = C / C_max
//	raw = cos((H - H_warm) * π/180)
//	T   = clamp(S^p * (w_h*raw + w_l*(L-0.5)), -1, 1)    p = 0.5
//
// Hue decides the direction (w_h=0.9). Saturation scales the whole reading:
// greys are neutral whatever their stored hue, and a more vivid tone is more
// definitely warm or cool — vivid blue is cooler than dull blue, not warmer.
// Lightness nudges slightly (dark oranges read slightly cooler than bright ones).
func TemperatureValue(h, c, l float64) float64 {
	s := NormalizedSaturation(c, l, h)
	if s <= 0 {
		return 0
	}
	raw := math.Cos((h - wmTempHWarm) * math.Pi / 180.0)
	t := math.Pow(s, wmTempSatExp) * (wmTempWH*raw + wmTempWL*(l-0.5))
	return Clamp(t, -1, 1)
}

// TemperatureLabel maps a continuous temperature value to "warm", "cool",
// or "neutral". Replaces the old hue-range lookup.
func TemperatureLabel(tv float64) string {
	switch {
	case tv > 0.15:
		return "warm"
	case tv < -0.15:
		return "cool"
	default:
		return "neutral"
	}
}
