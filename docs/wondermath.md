# WonderMath

WonderMath is the mathematical layer of Wondertone. It implements
WonderSpace's formulas: the expressive dimensions OKLCH does not have
(Energy, Temperature, Mood) and a few perceptual adjustments.

WonderMath lives in `space/`. All functions are pure — float64 in, float64
out, no state, no side effects. The constants are named and tunable without
touching logic.

---

## What WonderMath Does

Every Tone passes through WonderMath. The stored vocabulary values (Light,
Vibrancy, Hue, Energy, Mood) never change; Energy changes only the rendered
output. Hue is rendered exactly as stored, so a colour read from hex renders
back to the same hex.

---

## The Pipeline

Applied in this order during `Hex()` and all colour output:

### 1. Corrected Hue — removed in v0.6

Up to v0.5, vivid blues near 250° were nudged by up to −3° at render time.
It was removed because:

- the purple drift of blues is a CIELAB/LCH defect; Oklab was designed to be
  hue-linear near blue, and nothing showed OKLCH needs the fix;
- applied on render but not undone on parse, it broke hex round-trips:
  `#0000ff` came back as `#014abe`, and 1,252 of 4,096 sampled hex colours
  changed.

`space.CorrectedHue` is kept, deprecated, so existing callers still compile.

### 2. Perceived Chroma

At the same raw Vibrancy, yellow tends to look more vivid than blue.
WonderMath applies a per-hue weight `k(H)` and power-law shaping, aiming for
Vibrancy=80 to feel equally vivid at every hue. The result never exceeds the
gamut maximum:

```
C = C_max(L, H) × min(1, V^α × k(H))
α = 0.9
k(H) examples: Yellow (H≈60) = 0.85,  Blue (H≈240) = 1.10
```

A blue (k > 1) reaches C_max a little before Vibrancy 100. The k(H) values
are first estimates, interpolated linearly between control points; the taste
test in [ROADMAP.md](../ROADMAP.md) is meant to measure them.

### 3. Effective Chroma — Energy

Energy scales chroma by a power curve:

```
C_effective = C_base × E^γ    γ = 0.7
```

Energy=0.5 keeps 0.5^0.7 ≈ 62% of the chroma (linear would keep 50%), so
lower Energy fades gently at first. γ = 0.7 is a tuned value, not Stevens'
law: his exponent for saturation is 1.7. Whether it looks right is for the
taste test to measure.

### 4. Effective Lightness — low Energy dims

Low-Energy tones are dimmed slightly, so they recede. Full Energy leaves
lightness unchanged; nothing is ever brightened. Stored Light is never
modified — this is expression only:

```
L_effective = L + λ × (E^γ - 1)    λ = 0.04
```

### 5. Temperature Value

Not a hue-range lookup. A continuous formula factoring hue, saturation and
lightness. Range [-1, +1]:

```
S = C / C_max
T = clamp(√S × (w_h × cos((H - 50°) × π/180) + w_l × (L - 0.5)), -1, 1)
w_h = 0.9,  w_l = 0.1
```

Hue decides the direction; saturation scales the whole reading. Greys are
neutral whatever their stored hue, and a more vivid tone reads more
definitely warm or cool: vivid blue is cooler than dull blue.

### 6. Valence, Arousal, Dominance + Derived Mood

Mood is not a tag. It follows the PAD model of colour emotion (Valdez &
Mehrabian 1994): Pleasure (Wondertone calls it Valence), Arousal and
Dominance, each a weighted sum of brightness and saturation.

The inputs are centred to [-1, 1], as the paper's standardized variables are.
S is the **effective** saturation — chroma after Energy, over the gamut
maximum — so Energy acts on mood through saturation:

```
b = 2L − 1        s = 2S − 1

valence   = ( 0.69·b + 0.22·s) / 0.91
arousal   = (−0.31·b + 0.60·s) / 0.91
dominance = (−0.76·b + 0.32·s) / 1.08
```

Each is divided by its largest possible value, so all three span [-1, 1].
Light, colourful tones are pleasant; colourful tones are activating; dark
tones are dominant and light ones yielding.

**Derived mood is the nearest centre.** Each of the nine moods — vivid,
playful, urgent, warm, focused, mystical, airy, calm, deep — has a centre in
(valence, arousal, dominance, temperature). The derived mood is the closest
centre; temperature counts with weight 0.5, and ties go to the name that
sorts first. Every mood is reachable.

Each centre comes from a prototype tone (OKLCH lightness, effective
saturation, temperature), for example calm = (0.70, 0.25, 0.0) and
mystical = (0.30, 0.60, −0.6). These are first estimates, to be measured
by the taste test in [ROADMAP.md](../ROADMAP.md). `space.MoodCentres()`
lists them.

---

## Tuning

All constants sit at the top of `space/wondermath.go`, clearly named.
Adjust a constant — the entire pipeline shifts. Logic and values are
intentionally separated.
