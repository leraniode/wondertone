# Roadmap

What is planned for Wondertone's code.

Wondertone's theory lives in **WonderSpace**, research kept in the Leraniode
vault. Its findings land here as **WonderMath** changes in `space/`. The
vault's WonderMath audit (December 2026) checked every formula against the
code and the colour-emotion literature; most of this page comes from it.

| Status  | Meaning                                    |
| ------- | ------------------------------------------ |
| Next    | Decided; ready to build                    |
| Waiting | Needs a measurement or decision first      |
| Later   | Agreed direction, after v1                 |
| Closed  | Decided not to build                       |

---

## Next — Mood with three axes: Pleasure, Arousal, Dominance

Today Mood is derived from Valence and Arousal, fed raw 0–1 inputs. Valdez &
Mehrabian's equations, which the weights come from, expect **centred** inputs.
Because of that, valence never drops below −0.1, so `mystical` and `deep` can
never be derived, and arousal is missing the paper's brightness term.

The accepted fix adds the third PAD axis, **Dominance** (dark, saturated
colours feel dominant; light ones yielding). It replaces the earlier Coherence
idea, which had no basis in the literature.

With `b = 2L − 1` and `s = 2S − 1`, where S comes from the **effective**
chroma so Energy acts through saturation:

```
P = ( 0.69·b + 0.22·s) / 0.91
A = (−0.31·b + 0.60·s) / 0.91
D = (−0.76·b + 0.32·s) / 1.08
```

All three reach [−1, 1].

`space/`

- [ ] Centre the inputs; add the brightness term to arousal
- [ ] `Dominance(...) float64`, beside `Valence` and `Arousal`
- [ ] `DerivedMood` by **nearest centroid**: each named mood has a (P, A, D)
      centre; the closest one wins, ties broken by name. Replaces the
      threshold cascade and its temperature argument. This changes an exported
      signature, so it is a breaking change in `space/`.
- [ ] Mood centres as named, tunable values (first pass seeded from Russell &
      Mehrabian 1977 ratings; the taste test below refines them)
- [ ] Decide whether Temperature stays a separate attribute or enters P with a
      small weight

`tone/`

- [ ] `DominanceValue() float64`, beside `ValenceValue()` and `ArousalValue()`
- [ ] `DerivedMoodValue()` uses the new `DerivedMood`; the method itself does not change

Tests

- [ ] Every named mood is reachable by some tone
- [ ] P, A and D stay in [−1, 1] for any Light, Vibrancy, Hue and Energy
- [ ] A light, muted tone and a dark, muted one get different moods

---

## Next — WonderMath fixes from the audit

| # | Problem today | Fix |
|---|---|---|
| 1 | "Lightness glow" (`L + λ(E^γ − 1)`) never brightens; it only dims low-Energy tones | Make high Energy brighten, or document it as a dimming curve |
| 2 | The Energy comment says γ=0.7 is Stevens' exponent and makes Energy 0.5 "half as alive"; 0.5^0.7 keeps 62% of chroma, and Stevens' exponent for saturation is 1.7 | Call γ a tuned value; fix the comment and `docs/wondermath.md` |
| 3 | Temperature: greys get a temperature from their stored hue, and the chroma term always adds warmth, so vivid blue reads *less* cool | Let chroma scale the hue term: `cos(H−50°)·(a + b·C/Cmax)` |
| 4 | `PerceivedChroma` with k(240°)=1.10 asks for 110% of the gamut maximum, so gamut safety removes the blue boost | Clamp to Cmax, or apply k(H) inside the gamut ratio |
| 5 | `kHue`'s comment says Catmull-Rom; the code interpolates linearly | Make the comment match (or implement the spline) |
| 6 | The blue-drift correction (−3° at 250°) fixes a CIELAB defect; Oklab was designed to be hue-linear near blue, and sRGB blue sits at 264° | Keep only if a test shows it helps; otherwise remove |

Done: contrast is documented as WCAG 2.1, not APCA (Unreleased in the changelog).

---

## Waiting — taste test

Three parts of WonderMath rest on hand-picked numbers no one has checked
against what people see: the per-hue weight k(H), the Energy exponent γ and
the mood centres.

- [ ] A small page showing pairs of Tones, one question per pair ("which looks
      more vivid?", "which feels more alive?", "which feels calmer / heavier?")
- [ ] Record the answers and fit k(H), γ and the centres to them
- [ ] Keep the page and the results in the repo, so the numbers are measured

A few people, about twenty minutes each, is enough for a first pass.

---

## Later — after v1

- **Mood zones.** A tone's mood as a zone (centre and radius) instead of one
  label. The nearest-centroid model above is the first step.
- **DNA / State / Expression in the API.** WonderSpace treats Name as DNA
  (changed only through lineage) and Mood as State. Today `WithName` changes a
  name freely, and there is both a manual mood tag (`Mood()`) and a derived
  one (`DerivedMoodValue()`). The research will decide whether the API changes.

---

## Closed

Kept as WonderSpace theory, not Wondertone features:

- Coherence as a Mood axis (replaced by Dominance)
- a standalone spatial package
- animations (decay, boids, reaction-diffusion, SPH, phototaxis)
- emergence, family and lineage mechanics in code
- relational standoff and Proto collision mechanics
- Quantlet as a unit of code

Out of scope for this repository: named colour collections and palette
galleries (leraniode/glitter), test helpers (leraniode/x), tone file formats,
and adapters for other libraries.
