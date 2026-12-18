# duet

```go
import "github.com/leraniode/wondertone/duet"
```

A Tone is one colour. A Duet is two Tones that belong together: a **lead** and
a **trail**, a short hue step apart. The package owns the relationship between
them so every consumer does not have to reimplement it.

wondertone only defines what a duet *is*. Which duets exist, what they are
called, and what they are used for belongs to whoever builds on top of it.

## Creating

```go
d, err := duet.New(pink, violet, duet.Named("org"))

// from one tone and a hue step (may be negative)
d, err := duet.Adjacent(base, 38)

// for package-level vars
var Org = duet.Must(pink, violet, duet.Named("org"))
```

`New` validates the pair (see below) and returns an error if it is not a duet.

| Option          | Default | Meaning                              |
| --------------- | ------- | ------------------------------------ |
| `Named(s)`      | `""`    | the duet's name                      |
| `MinGap(deg)`   | 10      | smallest hue step that reads as two  |
| `MaxGap(deg)`   | 60      | largest hue step that reads as close |

## The gap

`Gap()` is the signed hue step from lead to trail, the short way round the
circle, in (-180, 180]. Pink (342°) to red (20°) is **+38°**, not -322°.
`duet.HueGap(a, b)` exposes the same calculation for plain hue values.

## Validation

`Validate()` returns a `Report`. A duet is valid when the lead and trail are
not the same tone, and `MinGap <= |gap| <= MaxGap`.

```go
r := d.Validate()
r.OK()     // bool
r.Gap      // signed gap
r.Issues   // []string, one per broken rule
```

## Blending

```go
d.Mix(0.5)       // OKLab blend; 0 = lead, 1 = trail
d.Mid()          // d.Mix(0.5)
d.Gradient(7)    // n >= 2 perceptual stops, lead to trail
```

## Transforms

Every method returns a new Duet.

```go
d.Swap()          // exchange lead and trail; the gap changes sign
d.Rotate(90)      // turn both halves; the gap is preserved
d.WithEnergy(0.4) // both halves
d.WithName("x")
```

## Legibility

Contrast uses the same WCAG 2.1 ratio as `tone.ContrastWith`.

```go
d.Contrast()                // lead vs trail, [1, 21]
d.ContrastOn(bg)            // lead, trail against a background
d.ReadableOn(bg, "AA")      // both halves clear the level ("AA" or "AAA")
```

## Building blocks

```go
lead, trail := d.Scales()   // 12-step ToneScale for each half
p, err := d.Palette()       // two-tone palette: "<name>.lead", "<name>.trail"
```
