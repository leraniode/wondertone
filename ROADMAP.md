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

## Done (Unreleased) — WonderMath fixes from the audit

Every formula item from the audit is closed:

| # | Problem | What changed |
|---|---|---|
| 1 | "Lightness glow" never brightened; it only dimmed low-Energy tones | Kept the behaviour and documented it as dimming: low Energy recedes, as the Energy concept says. No change to rendered colours |
| 2 | γ=0.7 was called Stevens' exponent, and Energy 0.5 "half as alive" | Documented as a tuned value that keeps 62% of chroma at Energy 0.5 |
| 3 | `PerceivedChroma` asked for up to 110% of the gamut maximum for blues | Clamped: `C = Cmax·min(1, V^α·k(H))`. Rendered colours barely change; the stored chroma is now honest |
| 4 | `kHue`'s comment said Catmull-Rom; the code is linear | Comment fixed |
| 5 | The blue-drift correction had no source | Removed from rendering: it broke hex round-trips (`#0000ff` came back as `#014abe`). `space.CorrectedHue` stays, deprecated |

Earlier, in v0.5: contrast documented as WCAG 2.1; Temperature scaled by
saturation.

---

## Open — contrast for dark interfaces

Wondertone's contrast is the WCAG 2.1 ratio, which is weak at telling dark
colours apart on dark grounds, and Leraniode's interfaces are dark-only.
APCA, the obvious better tool, is not an option here: its licence covers web
content only (Wondertone renders to terminals), it is patent-pending, and
other uses fall under AGPL v3.

- [ ] Decide: stay on WCAG 2.1 with its limits documented, or add a
      contrast measure of Wondertone's own, built on OKLCH lightness and
      aware of polarity (light text on dark vs dark on light). It must not
      be called APCA.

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
