# Roadmap

What is planned for Wondertone, and what is waiting on research.

Wondertone's theory lives in **WonderSpace**, a research document in the
Leraniode vault. Its findings land here as **WonderMath** changes in `space/`.
Nothing on this page is implemented until the research behind it is settled.

| Status   | Meaning                                              |
| -------- | ---------------------------------------------------- |
| Next     | Research done or nearly done; ready to plan the code |
| Blocked  | Waiting on a research decision                       |
| Later    | Agreed direction, after v1                           |
| Closed   | Decided not to build                                 |

---

## Blocked — Coherence, the third Mood axis

Mood in WonderSpace has three axes: Valence, Arousal and Coherence
(chaotic ←→ structured). Wondertone implements the first two. Without
Coherence, moods that share Valence and Arousal cannot be told apart.

**Waiting on research for:**

- the Coherence formula and its inputs (two candidates exist, neither chosen)
- its range: [-1, 1] like Valence and Arousal, or [0, 1]
- the full mood list once Coherence exists, and where each mood sits

**Planned code, once the formula is chosen:**

`space/`

- [ ] `Coherence(...) float64`: pure function, OKLCH units, like `Valence` and `Arousal`
- [ ] Named, tunable constants at the top of `wondermath.go` (`wmCoherence…`)
- [ ] `DerivedMood(valence, arousal, coherence, temperatureValue float64) string`

  Coherence is added as a new argument, not swapped for temperature:
  temperature still decides `playful` vs `vivid`, `warm` and `mystical`.
  This changes an exported signature, so it is a breaking change in `space/`.

`tone/`

- [ ] `CoherenceValue() float64`, next to `ValenceValue()` and `ArousalValue()`
- [ ] `DerivedMoodValue()` passes Coherence through; the method itself does not change

Tests

- [ ] Coherence stays in its range for any Light, Vibrancy, Hue and Energy
- [ ] It follows the behaviour rules the research settles on (one test per rule)
- [ ] Each of today's nine moods still comes out for the tones that produce it now,
      unless the research deliberately moves it
- [ ] Each new mood (for example `elegant`) has a tone that produces it

Docs

- [ ] `docs/wondermath.md`: Coherence formula and the new mood regions
- [ ] `docs/tone.md`: `CoherenceValue()`
- [ ] `CHANGELOG.md`, under the release that ships it

---

## Later — after v1

- **Mood zones.** A tone's mood as a zone (centre and radius) instead of a
  single label. The radius describes how flexible its temperament is.
- **DNA / State / Expression in the API.** WonderSpace treats Name as DNA
  (changes only through lineage) and Mood as State. Today `WithName` changes a
  name freely, and Wondertone has both a manual mood tag (`Mood()`) and a
  derived one (`DerivedMoodValue()`). The research will decide whether the
  API should change to match.

---

## Closed

Kept as WonderSpace theory, not Wondertone features:

- a standalone spatial package
- animations (decay, boids, reaction-diffusion, SPH, phototaxis)
- emergence, family and lineage mechanics in code
- relational standoff and Proto collision mechanics
- Quantlet as a unit of code

Also out of scope for this repository: named colour collections and palette
galleries (leraniode/glitter), test helpers (leraniode/x), tone file formats,
and adapters for other libraries.
