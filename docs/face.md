# Facial performance

A face adds 19 optional joints to the humanoid. The eyes and jaw already
belong to the body. Eye direction stays with the body performance, so a
character can look down and blink independently.

## Dialogue

Run `reel render -o greeting.mp4 examples/talking.reel` with a voice-enabled build. Write the dialogue once.

```reel
video "Greeting"
  voice phonon
scene welcome
  world style=clay
    camera eye=0,1.7,1 target=0,1.65,0 fov=31
    motion human.talk emotion=joy
      asset performer
  say "Maya, I'm back."
```

The jaw eases into vowels over a short window centered on each sample. Lip contacts still close on cue. Head nods follow phrase openings and can carry across short words.

The speaker follows all spoken lines in a scene, including `speak=` overrides. Use one speaker per scene up to 120 seconds. Start a new scene for a new speaker or emotion. The actor keeps a breathing pose. The planner binds jaw, gaze and expression after the voice timing is available. The standalone talk action uses the narration timeline and cannot be a child of a timed sequence. Neutral is the default expression. Without the optional face, a rig with a jaw can still open its mouth.

Provider word boundaries take precedence. When the voice returns audio alone, Reel estimates word timing using pauses and text length. Silent previews without cached narration estimate timing from text. The [speech sampler](../internal/movement/speech.go) maps English letters and common exceptions to mouth shapes. Write numbers as words. Pronunciation, accents, and sounds within a word remain approximate. The system cannot recover a performance from an arbitrary recording.

Lip rounding and closure lead jaw motion slightly. Watch the lips meet on M, B and P, and the lower lip rise on F and V. A pause closes the speaking jaw while the brows and cheeks can keep their expression. Compare the [Rhubarb mouth shapes](https://github.com/DanielSWolf/rhubarb-lip-sync#mouth-shapes) and [phoneme and viseme reference](https://learn.microsoft.com/en-us/azure/ai-services/speech-service/how-to-speech-synthesis-viseme#map-phonemes-to-visemes).

## Reading a performance

Watch the first movement, the peak and the release. Each region has its
own onset and hold. These are staged choices for six performances. An
expression alone cannot establish what someone feels.

| Performance | What to look for |
| --- | --- |
| Joy | The corners rise first. The cheeks lift, the eyes narrow and the jaw opens twice during the laugh. |
| Affection | A slower, smaller smile accompanies a blink and softly lowered lids. |
| Sadness | The upper lids droop. The inner brows lift while drawing together. The corners sink. |
| Anger | The inner brows pull down and in. The lids tighten. A pressed mouth opens briefly under a raised upper lip. |
| Fear | The eyes widen, the brows rise and draw together, and the mouth stretches sideways. |
| Surprise | Both ends of the brows rise. The eyes open wide before the jaw reaches its deepest drop. The corners draw inward. |

## From visible actions to joints

The [Carnegie Mellon FACS table](https://www.cs.cmu.edu/~face/facs.htm)
lists facial action units (AUs), examples and associated muscles. The
[Facial Action Coding System](https://www.paulekman.com/facial-action-coding-system/)
describes observable movements. This rig approximates a subset using joint
motion. The curve weights are artistic controls, independent of clinical
or FACS intensity ratings.

| Visible action | Anatomical reference | Rig approximation |
| --- | --- | --- |
| Inner and outer brow raise (1, 2), brow lower (4) | Medial and lateral frontalis, corrugator and depressor supercilii | Lift each brow end separately. Draw the inner end down and inward to knit the brow. |
| Upper lid raise (5), droop (41), blink (45) | Levator palpebrae superioris raises the lid. Relaxation and palpebral orbicularis oculi contribute to closure. | Move the upper lid most of the way, with a smaller opposing lower lid movement. Blend both toward the same seam on a blink. |
| Cheek raise (6), lid tightening (7) | Orbital and palpebral portions of orbicularis oculi | Lift the cheek and lower lid together, or narrow the lids independently. |
| Upper lip raise (10), corner pull (12), corner depression (15) | Levator labii superioris, zygomaticus major, depressor anguli oris | Lift the lip centre, pull corners up and out, or pull them down. |
| Stretch (20), funnel (22), press (24) | Risorius with platysma, orbicularis oris | Widen the corners, narrow and project the lips, or bring the lip centres together. |
| Lips part (25), jaw drop (26) | Lip separation can accompany several muscle actions. Mandibular depression changes the aperture. | Sample jaw pitch from the body action and move the lower lip farther than the upper lip. |

## Binding and speech

[FaceBones](../internal/movement/face.go) gives neutral centres in model
metres. The actor's left is positive X. All controls attach directly to
the head. Each side has BrowInner, BrowOuter, UpperLid, LowerLid, Cheek,
MouthCorner, UpperLip and LowerLip with a lowercase left or right prefix.
The centre controls are upperLip, lowerLip and tongue.

Sample FacePose with the normalized fraction of the whole action and
the [mouth weights](../internal/movement/mouth.go) at the same instant.
Apply the returned head-local translations and rotations once. Replace
the body's jaw key with the returned jaw key. Parenting the lower lip
under the jaw would move it twice.

Speech can close a laughing mouth, tuck the lower lip for F or V, or
lift the tongue while the eyes and cheeks keep acting. The side lip
joints follow the slope from each moving centre to its corner. A zero
mouth shape preserves the staged jaw. The blink also uses normalized
time, so its duration changes with clip length.

These controls approximate surface motion. They do not simulate tissue,
wrinkles, tooth contact or tongue deformation. The [regression tests](../internal/movement/face_test.go)
check joint motion and lid closure. Inspect the bound geometry in close-up
to check actual coverage and lip contact.
