package duet_test

import (
	"math"
	"testing"

	"github.com/leraniode/wondertone/duet"
	"github.com/leraniode/wondertone/tone"
)

func at(h float64) tone.Tone {
	return tone.New(tone.Light(64), tone.Vibrancy(92), tone.Hue(h))
}

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestHueGapTakesShortestWay(t *testing.T) {
	cases := []struct{ a, b, want float64 }{
		{342, 20, 38},   // wraps forward across 0°
		{20, 342, -38},  // wraps backward across 0°
		{190, 228, 38},  // plain forward
		{228, 190, -38}, // plain backward
		{0, 180, 180},   // exactly opposite resolves to +180
		{10, 10, 0},
	}
	for _, c := range cases {
		if got := duet.HueGap(c.a, c.b); !near(got, c.want) {
			t.Errorf("HueGap(%v, %v) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}

func TestNewValid(t *testing.T) {
	d, err := duet.New(at(342), at(20), duet.Named("wrap"))
	if err != nil {
		t.Fatal(err)
	}
	if !near(d.Gap(), 38) {
		t.Errorf("Gap = %v, want 38", d.Gap())
	}
	if d.Name() != "wrap" {
		t.Errorf("Name = %q", d.Name())
	}
	if !d.Validate().OK() {
		t.Errorf("Validate not OK: %s", d.Validate())
	}
}

func TestNewRejects(t *testing.T) {
	if _, err := duet.New(at(100), at(100)); err == nil {
		t.Error("identical tones should be rejected")
	}
	if _, err := duet.New(at(100), at(105)); err == nil {
		t.Error("5° gap is below the default minimum")
	}
	if _, err := duet.New(at(100), at(200)); err == nil {
		t.Error("100° gap is above the default maximum")
	}
}

func TestGapOptions(t *testing.T) {
	if _, err := duet.New(at(100), at(200), duet.MaxGap(120)); err != nil {
		t.Errorf("MaxGap(120) should allow a 100° gap: %v", err)
	}
	if _, err := duet.New(at(100), at(105), duet.MinGap(2)); err != nil {
		t.Errorf("MinGap(2) should allow a 5° gap: %v", err)
	}
}

func TestMustPanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("Must should panic on an invalid duet")
		}
	}()
	duet.Must(at(0), at(0))
}

func TestAdjacent(t *testing.T) {
	d, err := duet.Adjacent(at(304), 38)
	if err != nil {
		t.Fatal(err)
	}
	if !near(d.Gap(), 38) {
		t.Errorf("Gap = %v", d.Gap())
	}
	if d.Trail().Light() != d.Lead().Light() {
		t.Error("Adjacent should carry lightness over from the lead")
	}
	if _, err := duet.Adjacent(at(304), -38); err != nil {
		t.Errorf("negative step should be allowed: %v", err)
	}
}

func TestMixEndpointsAndMid(t *testing.T) {
	d := duet.Must(at(190), at(228))
	if !d.Mix(0).Equal(d.Lead()) {
		t.Error("Mix(0) should be the lead")
	}
	if !d.Mix(1).Equal(d.Trail()) {
		t.Error("Mix(1) should be the trail")
	}
	h := d.Mid().Hue()
	if h < 190 || h > 228 {
		t.Errorf("midpoint hue %.1f should sit between the halves", h)
	}
}

func TestGradient(t *testing.T) {
	d := duet.Must(at(190), at(228))
	g, err := d.Gradient(7)
	if err != nil {
		t.Fatal(err)
	}
	if len(g) != 7 {
		t.Fatalf("len = %d, want 7", len(g))
	}
	if !g[0].Equal(d.Lead()) || !g[6].Equal(d.Trail()) {
		t.Error("gradient should start at lead and end at trail")
	}
	if _, err := d.Gradient(1); err == nil {
		t.Error("Gradient(1) should error")
	}
}

func TestSwapNegatesGap(t *testing.T) {
	d := duet.Must(at(190), at(228))
	s := d.Swap()
	if !near(s.Gap(), -d.Gap()) {
		t.Errorf("swapped gap %v, want %v", s.Gap(), -d.Gap())
	}
	if !s.Lead().Equal(d.Trail()) {
		t.Error("Swap should exchange the halves")
	}
}

func TestRotatePreservesGap(t *testing.T) {
	d := duet.Must(at(342), at(20))
	r := d.Rotate(90)
	if math.Abs(r.Gap()-d.Gap()) > 1e-6 {
		t.Errorf("rotated gap %v, want %v", r.Gap(), d.Gap())
	}
}

func TestWithEnergyAppliesToBoth(t *testing.T) {
	d := duet.Must(at(190), at(228)).WithEnergy(0.4)
	if d.Lead().Energy() != 0.4 || d.Trail().Energy() != 0.4 {
		t.Errorf("energy = %v / %v, want 0.4 / 0.4", d.Lead().Energy(), d.Trail().Energy())
	}
}

func TestImmutable(t *testing.T) {
	d := duet.Must(at(190), at(228), duet.Named("a"))
	_ = d.Swap()
	_ = d.WithName("b")
	_ = d.Rotate(40)
	if d.Name() != "a" || !near(d.Gap(), 38) {
		t.Error("transforms must not mutate the receiver")
	}
}

func TestLegibility(t *testing.T) {
	d := duet.Must(at(190), at(228))
	dark := tone.New(tone.Light(8), tone.Vibrancy(10), tone.Hue(296))
	light := tone.New(tone.Light(98), tone.Vibrancy(2), tone.Hue(296))
	if l, tr := d.ContrastOn(dark); l < 1 || tr < 1 {
		t.Errorf("contrast ratios out of range: %v %v", l, tr)
	}
	if !d.ReadableOn(dark, "AA") {
		t.Error("L64 tones should clear AA on a near-black page")
	}
	if d.ReadableOn(light, "AAA") {
		t.Error("L64 tones should not clear AAA on near-white")
	}
	if c := d.Contrast(); c < 1 || c > 21 {
		t.Errorf("Contrast = %v out of [1,21]", c)
	}
}

func TestPaletteNamesAndScales(t *testing.T) {
	d := duet.Must(at(190), at(228), duet.Named("tide"))
	p, err := d.Palette()
	if err != nil {
		t.Fatal(err)
	}
	if p.Len() != 2 || !p.Has("tide.lead") || !p.Has("tide.trail") {
		t.Errorf("unexpected palette: len=%d", p.Len())
	}
	un, err := duet.Must(at(190), at(228)).Palette()
	if err != nil || !un.Has("duet.lead") {
		t.Errorf("unnamed duet should fall back to %q", "duet")
	}
	ls, ts := d.Scales()
	if ls.Solid().Hue() != d.Lead().Hue() || ts.Solid().Hue() != d.Trail().Hue() {
		t.Error("scales should keep each half's hue")
	}
}

func TestString(t *testing.T) {
	if s := duet.Must(at(190), at(228), duet.Named("x")).String(); s == "" {
		t.Error("empty String")
	}
}
