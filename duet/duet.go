// Package duet pairs two neighbouring Tones into a single Duet.
//
// A Tone is one colour. A Duet is two Tones that belong together: a lead and
// a trail, a short hue step apart. The package owns the relationship between
// them (the signed hue gap, mixing, gradients, legibility on a background)
// so every consumer does not have to reimplement it.
//
//	d, err := duet.New(pink, violet, duet.Named("org"))
//
//	d.Gap()            // +38 or -38: signed hue step from lead to trail
//	d.Mix(0.5)         // OKLab midpoint between the two halves
//	d.Gradient(7)      // seven perceptual stops, lead to trail
//	d.ReadableOn(bg, "AA")
//
// A Duet is immutable. Every method returns a new value.
//
// wondertone only defines what a duet is. Which duets exist, what they are
// called and what they are used for belongs to whoever builds on top of it.
package duet

import (
	"fmt"
	"math"
	"strings"

	"github.com/leraniode/wondertone/mix"
	"github.com/leraniode/wondertone/palette"
	"github.com/leraniode/wondertone/tone"
)

const (
	// DefaultMinGap is the smallest hue step, in degrees, that still reads as
	// two colours rather than one.
	DefaultMinGap = 10.0
	// DefaultMaxGap is the largest hue step, in degrees, that still reads as
	// neighbours rather than two unrelated colours.
	DefaultMaxGap = 60.0
)

// Duet is a validated pair of neighbouring Tones.
type Duet struct {
	name   string
	lead   tone.Tone
	trail  tone.Tone
	minGap float64
	maxGap float64
}

// Option configures a Duet during construction.
type Option func(*Duet)

// Named gives the Duet a name.
func Named(name string) Option { return func(d *Duet) { d.name = name } }

// MinGap sets the smallest allowed hue step in degrees. Default 10.
func MinGap(deg float64) Option { return func(d *Duet) { d.minGap = math.Abs(deg) } }

// MaxGap sets the largest allowed hue step in degrees. Default 60.
func MaxGap(deg float64) Option { return func(d *Duet) { d.maxGap = math.Abs(deg) } }

// New pairs lead and trail into a Duet. It returns an error when the pair is
// not a valid duet: see Validate for the rules.
func New(lead, trail tone.Tone, opts ...Option) (Duet, error) {
	d := Duet{lead: lead, trail: trail, minGap: DefaultMinGap, maxGap: DefaultMaxGap}
	for _, o := range opts {
		o(&d)
	}
	if r := d.Validate(); !r.OK() {
		return Duet{}, fmt.Errorf("wondertone/duet: %s", strings.Join(r.Issues, "; "))
	}
	return d, nil
}

// Must is like New but panics on error. Safe for package-level vars.
func Must(lead, trail tone.Tone, opts ...Option) Duet {
	d, err := New(lead, trail, opts...)
	if err != nil {
		panic(err)
	}
	return d
}

// Adjacent builds the Duet whose trail sits deg degrees of hue away from lead.
// Lightness, vibrancy and energy are carried over from lead. deg may be
// negative.
func Adjacent(lead tone.Tone, deg float64, opts ...Option) (Duet, error) {
	return New(lead, lead.Rotate(deg), opts...)
}

// --- Accessors ---

// Name returns the Duet's name.
func (d Duet) Name() string { return d.name }

// Lead returns the leading Tone.
func (d Duet) Lead() tone.Tone { return d.lead }

// Trail returns the trailing Tone.
func (d Duet) Trail() tone.Tone { return d.trail }

// Tones returns the lead and trail as a slice, lead first.
func (d Duet) Tones() []tone.Tone { return []tone.Tone{d.lead, d.trail} }

// Gap returns the signed hue step from lead to trail, in degrees, taking the
// shortest way round the circle: (-180, 180]. Pink (342) to red (20) is +38,
// not -322.
func (d Duet) Gap() float64 { return HueGap(d.lead.Hue(), d.trail.Hue()) }

// HueGap returns the signed shortest hue distance from a to b in degrees,
// in (-180, 180].
func HueGap(a, b float64) float64 {
	g := math.Mod(b-a, 360)
	if g > 180 {
		g -= 360
	}
	if g <= -180 {
		g += 360
	}
	return g
}

// --- Validation ---

// Report is the result of validating a Duet.
type Report struct {
	// Gap is the signed hue step from lead to trail.
	Gap float64
	// Issues lists every rule the Duet breaks. Empty means valid.
	Issues []string
}

// OK reports whether the Duet passed every rule.
func (r Report) OK() bool { return len(r.Issues) == 0 }

func (r Report) String() string {
	if r.OK() {
		return fmt.Sprintf("duet ok (gap %+.1f°)", r.Gap)
	}
	return fmt.Sprintf("duet invalid (gap %+.1f°): %s", r.Gap, strings.Join(r.Issues, "; "))
}

// Validate checks that the pair really is a duet: the hue step must be at
// least MinGap and at most MaxGap, and the two halves must not be the same
// colour.
func (d Duet) Validate() Report {
	r := Report{Gap: d.Gap()}
	abs := math.Abs(r.Gap)
	if d.lead.Equal(d.trail) {
		r.Issues = append(r.Issues, "lead and trail are the same tone")
	}
	if abs < d.minGap {
		r.Issues = append(r.Issues, fmt.Sprintf("hue gap %.1f° is below the minimum %.1f°", abs, d.minGap))
	}
	if abs > d.maxGap {
		r.Issues = append(r.Issues, fmt.Sprintf("hue gap %.1f° is above the maximum %.1f°", abs, d.maxGap))
	}
	return r
}

// --- Blending ---

// Mix blends lead into trail in OKLab space at t [0–1]. t=0 is lead,
// t=1 is trail.
func (d Duet) Mix(t float64) tone.Tone { return mix.Mix(d.lead, d.trail, t) }

// Mid returns the perceptual midpoint of the pair.
func (d Duet) Mid() tone.Tone { return d.Mix(0.5) }

// Gradient returns n perceptual stops from lead to trail. n must be at
// least 2.
func (d Duet) Gradient(n int) ([]tone.Tone, error) {
	return mix.Gradient(d.lead, d.trail, n)
}

// --- Transforms ---

// Swap returns the Duet with lead and trail exchanged. The gap changes sign.
func (d Duet) Swap() Duet {
	d.lead, d.trail = d.trail, d.lead
	return d
}

// Rotate turns both halves by deg degrees of hue, preserving the gap.
func (d Duet) Rotate(deg float64) Duet {
	d.lead = d.lead.Rotate(deg)
	d.trail = d.trail.Rotate(deg)
	return d
}

// WithEnergy sets the energy of both halves.
func (d Duet) WithEnergy(e float64) Duet {
	d.lead = d.lead.WithEnergy(e)
	d.trail = d.trail.WithEnergy(e)
	return d
}

// WithName returns the Duet with a new name.
func (d Duet) WithName(name string) Duet {
	d.name = name
	return d
}

// --- Legibility ---

// Contrast returns the WCAG 2.1 contrast ratio between the two halves [1–21].
// It says how separable they are when drawn side by side.
func (d Duet) Contrast() float64 { return d.lead.ContrastWith(d.trail) }

// ContrastOn returns the WCAG 2.1 contrast ratio of each half against bg.
func (d Duet) ContrastOn(bg tone.Tone) (lead, trail float64) {
	return d.lead.ContrastWith(bg), d.trail.ContrastWith(bg)
}

// ReadableOn reports whether both halves meet level ("AA" 4.5:1 or
// "AAA" 7.0:1) against bg.
func (d Duet) ReadableOn(bg tone.Tone, level string) bool {
	target := 4.5
	if level == "AAA" {
		target = 7.0
	}
	l, t := d.ContrastOn(bg)
	return l >= target && t >= target
}

// --- Building blocks ---

// Scales returns the 12-step tone scale of each half.
func (d Duet) Scales() (lead, trail tone.ToneScale) {
	return d.lead.Scale(), d.trail.Scale()
}

// Palette returns the Duet as a two-tone Palette. The tones are named
// "<name>.lead" and "<name>.trail"; an unnamed Duet uses "duet".
func (d Duet) Palette() (*palette.Palette, error) {
	n := d.name
	if n == "" {
		n = "duet"
	}
	return palette.New(n).
		Add(d.lead.WithName(n + ".lead")).
		Add(d.trail.WithName(n + ".trail")).
		Build()
}

func (d Duet) String() string {
	n := d.name
	if n == "" {
		n = "duet"
	}
	return fmt.Sprintf("%s(%s → %s, %+.0f°)", n, d.lead.Hex(), d.trail.Hex(), d.Gap())
}
