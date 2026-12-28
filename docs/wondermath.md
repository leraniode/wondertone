# WonderMath

WonderMath is the mathematical layer of Wondertone. It is the implementation
of WonderSpace formulas and logic — what transforms wondertone from a plain
OKLCH library into a perceptual colour intelligence system.

WonderMath lives in `space/`. All functions are pure — float64 in, float64
out, no state, no side effects. The constants are named and tunable without
touching logic.

---

## What WonderMath Does

Every Tone passes through WonderMath at render time. The stored vocabulary
values (Light, Vibrancy, Hue, Energy, Mood) never change. Only the rendered
output is corrected and enriched.

---

## The Pipeline

Applied in this order during `Hex()` and all colour output:

### 1. Corrected Hue

OKLCH has a known residual non-linearity in the blue region (~H=220–280):
vivid blues drift toward purple. WonderMath applies a chroma-weighted
Gaussian correction that nudges them back. Greys (C≈0) are never touched.

```
H' = H + A × exp(-(H - H₀)² / (2w²)) × (C / C_max)
H₀ = 250°,  w = 30°,  A = -3°
```

### 2. Perceived Chroma

At the same raw Vibrancy, yellow looks more vivid than blue — not a
formula error but how the eye works. WonderMath applies a per-hue
weight `k(H)` and power-law shaping so that Vibrancy=80 feels equally
vivid at every hue.

```
C = C_max(L, H) × V^α × k(H)
α = 0.9
k(H) examples: Yellow (H≈60) = 0.85,  Blue (H≈240) = 1.10
```

### 3. Effective Chroma — Energy (Stevens' power law)

Linear Energy scaling feels perceptually wrong. Energy=0.5 on a linear
scale still feels ~65% alive. Stevens' power law corrects this:

```
C_effective = C_base × E^γ    γ = 0.7
```

Energy=0.5 now genuinely feels half as alive.

### 4. Effective Lightness — Energy glow

High-Energy tones receive a subtle lightness boost. Stored Light is never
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
