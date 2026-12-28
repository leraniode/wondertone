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

## Done (Unreleased) — Mood with three axes: Pleasure, Arousal, Dominance

Mood now follows the PAD model (Valdez & Mehrabian 1994) with centred inputs,
adds **Dominance** (which replaces the earlier Coherence idea), and picks the
nearest mood centre. Every named mood is reachable; before, `mystical` and
`deep` never were. Formulas: `docs/wondermath.md` §6.

- [x] Centre the inputs; add the brightness term to arousal
- [x] `space.Dominance` and `Tone.DominanceValue()`
- [x] `DerivedMood(valence, arousal, dominance, temperature)` by nearest centre,
      ties broken by name
- [x] Mood reads effective saturation, so Energy acts through saturation
- [x] Tests: every mood reachable, axes in [−1, 1], light and dark muted
      tones differ, Energy lowers arousal

Choices made in the code, open to change:

- **Temperature is a fourth coordinate** in the distance, weighted 0.5, rather
  than part of Valence. It is what separates `playful` from `vivid` and gives
  `warm` and `mystical` their meaning.
- **Centres come from prototype tones** (lightness, saturation, temperature)
  rather than Russell & Mehrabian's ratings for emotion words, since in this
  model valence, arousal and dominance all follow from lightness and
  saturation. The taste test below should replace them with measured ones.

Still open:

- [ ] New moods such as `elegant` (dark, muted, restrained) — one centre each

---

## Next — WonderMath fixes from the audit

| # | Problem today | Fix |
|---|---|---|
| 1 | "Lightness glow" (`L + λ(E^γ − 1)`) never brightens; it only dims low-Energy tones | Make high Energy brighten, or document it as a dimming curve |
| 2 | The Energy comment says γ=0.7 is Stevens' exponent and makes Energy 0.5 "half as alive"; 0.5^0.7 keeps 62% of chroma, and Stevens' exponent for saturation is 1.7 | Call γ a tuned value; fix the comment and `docs/wondermath.md` |
| 3 | `PerceivedChroma` with k(240°)=1.10 asks for 110% of the gamut maximum, so gamut safety removes the blue boost | Clamp to Cmax, or apply k(H) inside the gamut ratio |
| 4 | `kHue`'s comment says Catmull-Rom; the code interpolates linearly | Make the comment match (or implement the spline) |
| 5 | The blue-drift correction (−3° at 250°) fixes a CIELAB defect; Oklab was designed to be hue-linear near blue, and sRGB blue sits at 264° | Keep only if a test shows it helps; otherwise remove |

Done (Unreleased in the changelog):

- Contrast is documented as WCAG 2.1, not APCA.
- Temperature: saturation scales the whole reading,
  `T = √S·(0.9·cos(H−50°) + 0.1·(L−0.5))`. Greys are neutral at any hue, and
  vivid blue reads cooler than dull blue.

---

## Waiting — taste test

Three parts of WonderMath rest on hand-picked numbers no one has checked
against what people see: the per-hue weight k(H), the Energy exponent γ and
the mood centres (`space/mood.go`).

- [ ] A small page showing pairs of Tones, one question per pair ("which looks
      more vivid?", "which feels more alive?", "which feels calmer / heavier?")
- [ ] Record the answers and fit k(H), γ and the centres to them
- [ ] Keep the page and the results in the repo, so the numbers are measured

A few people, about twenty minutes each, is enough for a first pass.

---

## Later — after v1

- **Mood zones.** A tone's mood as a zone (centre and radius) instead of one
  label. The nearest-centre model is the first step.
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
