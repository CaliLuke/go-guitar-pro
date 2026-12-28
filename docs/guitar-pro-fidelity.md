# Guitar Pro 8 fidelity audit

Guitar Pro 8.1.5 build 31 reopened **410 of 410** GP8 exports. It produced usable
saves from **401** original files. Of those pairs, **396** have identical system
layouts. Five GP5 first parts have different automatic line breaks. Every
compared pair has identical native renderer files, binary stylesheet settings,
part and layout configuration files, sound selections and mixer events.

The [fixture register](guitar-pro-fidelity.csv) gives both SHA-256 digests, the
original and current converter flags, the comparison using the native saves
described below, and per-file totals. Spaces separate feature names.
For paired files an empty flag cell means no differences in that comparison.
Rows marked `export only` have no source reference and no flag comparison. The register counts the fixture
paths separately even if they contain the same bytes.

## Accounting for the 148 flags

The initial comparison counted one flag per file and feature family. Guitar
Pro's command-line converter saved each original and each Go export as GP8.
AlphaTab 1.10.0 then read both converted files. Both converter columns use
this same method and the same 401 source files. The repository's independent
conformance suite uses the separately pinned 1.9.0.
Guitar Pro's own imports and saves decide the expected behavior.

| Family | Original flags | Still flagged from original set | New flags | Native result |
| --- | ---: | ---: | ---: | --- |
| Stylesheet | 121 | 121 | 0 | All 121 match |
| System layout | 17 | 8 | 32 | All 17 original cases match. Five of the new cases differ |
| Volume automation | 1 | 1 | 0 | Same seven gain points in the affected track |
| Chord diagram and display | 2 | 0 | 0 | Diagram and display flags cleared |
| Note vibrato, accidentals, bends and technique | 7 | 0 | 0 | All seven flags cleared |
| **Total** | **148** | **130** | **32** | **Five first-part layouts differ** |

The first run covered 130 flagged files. The current comparison has 162 flags
across 122 files. Of the original 148, 18 cleared and 130 remain visible in the
secondary reader. Adding explicit desktop-style breaks to 32 more legacy files
creates 32 new flags because the original files lack a stored system array.
Removing those arrays would lose 27 exact matches and change the other five
to the GP8 default of three bars per line. The comparison retains every flag.

**Changing only the reference saves** to desktop Save As for GP3–6 leaves
seven flags in the same comparison. Five are the layouts listed below. The
other two are a bend on `fade-to-black.gp4` at 6/163/0/0/0 and vibrato on
`Demo v5.gp5` at 1/45/0/4/0. Each of those values changed in three of six
source imports. None of the 148 original file and family combinations
differs in this desktop-based comparison. The register's `native_pair_flags`
column records the seven flags. Additional raw GPIF differences that this
reader does not expose are listed separately below.

### Stylesheet

The legacy-to-GP8 command-line conversion produces a 3,395-byte renderer
and an unset `stylesheet.hideDynamics` in the comparison. Converting the Go
export produces a 3,434-byte renderer and `true`. The desktop copies agree. Each of the 121 GP3–5 files produced the same
3,445-byte `Content/Stylesheets/score.gpss` in the desktop source save, the
raw Go export and the desktop save of that export. Its SHA-256 is
`14948403ff5aea244910a46095f56b990e120b86e2584b8e140123d67753fdd4`.
Changing the native dynamics flag to clear the secondary comparison would
change the file Guitar Pro uses.

Across the 401 pairs, all 1,632 renderer files match byte for byte, including
part views. All 262,254 binary stylesheet entries match by key, type and
encoded value. Record order is immaterial. Both `Content/PartConfiguration`
and `Content/LayoutConfiguration` match byte for byte for every pair.
The check includes GP7 and GP8 scores with more than 64 stylesheet entries
and the separate percussion part visibility in `gp8/gp6-percussion-elements.gp`.

### Gain and patch changes

In `testdata/gp6/full-song.gpx`, track 7 has these seven gain settings.
Bar, staff, voice, beat, note and track indexes in this document start at zero.

| Bar | 0 | 29 | 85 | 87 | 89 | 94 | 95 |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Gain | 0.66 | 0.58 | 0.5 | 0 | 0.61 | 0.5 | 0 |

At bars 29 and 85, voice 0, beat 0, the converted source has gain at
automation index 0. In the converted export, the sound change occupies index 0 and
gain moves to 1. This yields two missing and two added array entries with
unchanged values. Desktop Guitar Pro switches from String Ensemble 2 to
String Ensemble 1 and back at those bars. Dropping the sound changes would
break playback. The desktop reference also switches from Acoustic Grand
Piano to Vibraphone and back on track 5 at bars 37 and 45, and from Timpani
to French Horn on track 9 at bar 67. Native patch order, selection visibility
and beat variations agree after export. The native command-line GPX import
alone omits these switches, which is why the desktop comparison matters.

The pickup check varied the ordered GP6 pickup IDs independently in a
control copy of `score-info.gpx`. Guitar Pro maps (0, −1), (0, 1), (1, −1),
(1, 2) and (2, −1) to switch positions 0 through 4 respectively. Other
tested pairs mapped to zero. The two volume and tone values travel with
the track's pickups. Changing only the opening bank change's pickup ID
left the switch unchanged.

## Five remaining automatic layouts

Only the opening track's `SystemsLayout` differs. Score-wide counts, default
counts and the other tracks agree. The table numbers systems from **one**.
Each vector lists the number of bars per system, left to right, starting at
the first system. Every vector sums to the source bar count.

| Input | Bars | First differing system | Source systems | Export systems |
| --- | ---: | ---: | ---: | ---: |
| `testdata/gp5/canon.gp5` | 224 | 3 | 53 | 55 |
| `testdata/gp5/full-song.gp5` | 96 | 18 | 19 | 19 |
| `testdata/gp5/motherload-percussion-grace.gp5` | 184 | 3 | 46 | 45 |
| `testdata/gp5/nightwish.gp5` | 96 | 15 | 19 | 19 |
| `upstream/guitarpro5/chord-name-overflow.gp5` | 193 | 4 | 34 | 34 |

**canon.gp5**

```text
Source  9 5 3 4 3 4 5 6 6 6 5 5 4 4 4 4 4 4 4 6 3 6 3 4 3 5 3 4 4 4 3 3 5 5 3 3 3 3 4 4 4 4 4 3 4 4 4 5 7 5 5 2 3
Export  9 5 2 4 4 4 5 6 6 6 5 5 4 4 4 4 4 3 4 5 4 5 4 4 3 3 4 3 4 4 4 3 5 5 3 3 2 3 2 3 4 4 4 4 4 3 4 3 5 5 6 5 4 3 2
```

**full-song.gp5**

```text
Source  7 5 5 5 5 5 4 5 5 5 7 8 5 4 4 4 4 5 4
Export  7 5 5 5 5 5 4 5 5 5 7 8 5 4 4 4 4 4 5
```

**motherload-percussion-grace.gp5**

```text
Source  5 4 3 4 3 4 3 4 4 4 4 4 4 4 4 3 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 7
Export  5 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 7
```

**nightwish.gp5**

```text
Source  7 5 5 5 5 5 4 5 5 5 7 8 5 4 5 5 4 6 1
Export  7 5 5 5 5 5 4 5 5 5 7 8 5 4 4 4 4 4 5
```

**chord-name-overflow.gp5**

```text
Source  7 6 6 6 5 6 6 6 5 5 5 5 6 6 6 6 6 5 5 5 5 6 5 6 6 6 6 5 5 5 5 7 7 6
Export  7 6 6 5 6 6 6 6 5 5 5 6 6 5 6 6 6 5 5 5 6 6 5 6 6 6 5 5 5 5 5 6 7 7
```
GP5 has no authored bar-count vector for these parts. The desktop engraver
generates one at import. A GP8 save with an empty vector instead starts with
three bars per system. The library estimates widths from beat columns, rests,
graces, annotations, subdivisions and meter changes. The estimate cannot
recover exact glyph spacing. Each source vector reproduced on a second independent
desktop import. A single density threshold cannot distinguish
all of these lines. For example, in `full-song.gp5` the source fits five bars
at bars 87–91, while the estimate fits four. Reducing the width of all dense
bars also moves earlier breaks that already match. The two 96-bar inputs
even require different breaks over the same rhythmic pattern, with different
notation settings. No fixture identities or filename-specific counts are
used. An explicit `Track.SystemLayout` takes priority over estimation.

## Additional native observations

The reference and export have the same 82,154 beat and 98,732 note locations.
The following checks distinguish differences in generated placement, internal
references and source data that the library deliberately retains.

* **Hidden fret positions.** Six standard-only tracks in
  `testdata/gp6/full-song.gpx` contain 1,487 absolute pitches without an
  authored tuning. Guitar Pro assigns different hidden string and fret
  pairs on 169 notes. The counts by staff are 6 on staff 1, 81 on staff 2,
  78 on staff 5 and 4 on staff 9. In both saves, adding each fret to its
  open string gives the same MIDI pitch. Two additional native imports reproduced the same
  hidden placements. All 295 tie records in the file
  match, including 196 on these six tracks. For example, at 2/13/0/0/0
  the desktop uses string 3 fret 17 and the export uses string 4 fret 13.
  Both yield 72. Omitting the positions in a control changed 1,383 strings
  and all 1,487 frets. The exporter reserves held strings, then assigns
  descending pitches to available strings. The source contains no choice
  between equivalent fingerings. These positions can become visible if
  tablature is subsequently enabled.

  | Staff | Affected bars, inclusive | Notes |
  | ---: | --- | ---: |
  | 1 | 45–50 | 6 |
  | 2 | 13–28, 39–42, 44 | 81 |
  | 5 | 45–48, 51–54, 57–58, 60–62, 65–70, 72–74, 77–78, 80–82, 86, 88–90, 93 | 78 |
  | 9 | 67 | 4 |

* **Percussion.** 11,669 numeric articulation indexes in ten files refer
  to different table slots. Resolving each slot through the owning staff's
  instrument set gives equal element names, types, soundbanks and articulation
  fields apart from the input key below. Staff lines, noteheads and output
  MIDI numbers agree. Guitar Pro rewrites GP5 input key 40 to 38 on 92 hits
  in `nightwish.gp5` and one in `upstream/guitarpro5/percussion-all.gp5`. The library preserves the
  original key for editing and uses the same Master-Snare output 38. Rewriting
  the input would lose the source key. See
  [the public percussion tests](../integration/legacy_percussion_test.go).
* **Tuning captions.** In 12 files the first source save has 25 additional
  nonempty `Staff/Properties/Name` values. A second native conversion
  clears them. These are sibling names, distinct from the tuning property
  and its label. The register counts the affected staves per file.
* **Split CDATA.** In `testdata/gp7/faulty.gp`, `testdata/gp8/faulty.gp` and
  `upstream/guitarpro8/orphan-tempo-automation.gp`, the first CDATA span
  for title and artist is empty. Guitar Pro reads blank fields. The library
  retains the text in subsequent spans. Discarding it would erase metadata.

### Variable desktop imports

Six independent desktop saves of each unchanged source below produced
different bend and vibrato values. Each row counts saves that produced the
listed alternate value. Other saves matched the export at that location.
There is no single stable native value to target. The exporter keeps the
source-derived value. Coordinates are staff/bar/voice/beat/note. Bend values
use the numeric GPIF property units.

| Input | Location | Property | Export | Alternate native value | Saves |
| --- | --- | --- | ---: | ---: | ---: |
| fade-to-black.gp4 | 2/16/0/0/0 | Vibrato | absent | Wide | 1/6 |
| fade-to-black.gp4 | 2/78/0/1/0 | BendDestinationValue | 100 | 0 | 1/6 |
| fade-to-black.gp4 | 2/78/0/1/0 | BendMiddleValue | 50 | 100 | 1/6 |
| fade-to-black.gp4 | 2/78/0/1/1 | BendDestinationValue | 100 | 0 | 1/6 |
| fade-to-black.gp4 | 2/78/0/1/1 | BendMiddleValue | 50 | 100 | 1/6 |
| fade-to-black.gp4 | 2/78/0/2/0 | BendMiddleValue | 50 | 0 | 1/6 |
| fade-to-black.gp4 | 2/78/0/2/1 | BendMiddleValue | 50 | 0 | 1/6 |
| fade-to-black.gp4 | 2/79/0/3/0 | BendDestinationValue | 100 | 0 | 4/6 |
| fade-to-black.gp4 | 2/79/0/3/0 | BendMiddleValue | 50 | 100 | 4/6 |
| fade-to-black.gp4 | 2/79/0/3/1 | BendDestinationValue | 100 | 0 | 4/6 |
| fade-to-black.gp4 | 2/79/0/3/1 | BendMiddleValue | 50 | 100 | 4/6 |
| fade-to-black.gp4 | 2/80/0/0/0 | BendMiddleValue | 50 | 0 | 1/6 |
| fade-to-black.gp4 | 2/80/0/0/1 | BendMiddleValue | 50 | 0 | 1/6 |
| fade-to-black.gp4 | 6/162/0/2/0 | BendDestinationValue | 100 | 0 | 1/6 |
| fade-to-black.gp4 | 6/162/0/2/0 | BendMiddleValue | 100 | 50 | 1/6 |
| fade-to-black.gp4 | 6/163/0/0/0 | BendDestinationValue | 100 | 0 | 3/6 |
| fade-to-black.gp4 | 6/163/0/0/0 | BendMiddleValue | 100 | 50 | 3/6 |
| fade-to-black.gp4 | 6/169/0/4/0 | BendDestinationValue | 0 | 25 | 1/6 |
| fade-to-black.gp4 | 6/169/0/4/0 | BendMiddleValue | 0 | 12.5 | 1/6 |
| fade-to-black.gp4 | 6/169/0/5/0 | BendDestinationValue | 25 | 0 | 1/6 |
| fade-to-black.gp4 | 6/169/0/5/0 | BendMiddleValue | 12.5 | 25 | 1/6 |
| Demo v5.gp5 | 1/17/0/4/0 | Vibrato | absent | Slight | 2/6 |
| Demo v5.gp5 | 1/21/0/4/0 | Vibrato | absent | Slight | 1/6 |
| Demo v5.gp5 | 1/41/0/4/0 | Vibrato | absent | Slight | 2/6 |
| Demo v5.gp5 | 1/45/0/4/0 | Vibrato | absent | Slight | 3/6 |

## Inputs without a native reference save

Guitar Pro's converter failed to produce a readable GP8 archive from these
nine originals. The GP6 file is a percussion fixture. The other eight are
minimal GPIF archives, six containing only `Content/score.gpif` and two also
containing part and layout configuration. All nine Go exports reopened in
Guitar Pro. No source-to-export equivalence is claimed for them.

* `testdata/gp6/percussion-elements.gpx`
* `testdata/gp8/beat-timer.gp`
* `testdata/gp8/chord-display.gp`
* `testdata/gp8/grace-timer-sequence.gp`
* `testdata/gp8/grace-timer.gp`
* `testdata/gp8/multi-rest-preferences.gp`
* `testdata/gp8/section-track-names.gp`
* `testdata/gp8/staff-notation-settings.gp`
* `testdata/gp8/string-number-display.gp`

## Reproduction and limits

1. Resolve `testdata/` paths from this repository. For `upstream/`, replace
   that prefix with `packages/alphatab/test-data/` at AlphaTab revision
   `49c8adc421af6f0db7b82b2c795aaff63128ed92`. All 73 upstream inputs
   match that revision. Check the source digest before comparing.
2. Call `gp.ParseFile(path)`, then `gp.Export(song, gp.ExportFormatGP8)`.
   Write the returned bytes to a new file. Two independent exports of each
   input produced the same archive digest in this run.
3. Open the original and export separately in Guitar Pro. Use File → Save As
   with fresh filenames for GP3–5 (121 pairs) and GP6 (38 pairs). For GP7–8
   (242 comparable pairs), run the native converter separately on the input
   and export in clean directories. The converter also checked all 410 exports.

   ```sh
   "/Applications/Guitar Pro 8.app/Contents/MacOS/GuitarPro" convert --input "$input" --output "$output"
   ```

4. Test the ZIP members and compare the renderer and configuration files
   above. Decode the big-endian binary stylesheet count, then compare records
   by key, type and value. In `Content/score.gpif`, compare the score and
   all tracks' layout arrays and defaults, including the wire spelling
   `SystemsDefautLayout`. Resolve bar, voice, beat, rhythm and note IDs
   before comparing by musical location. Compare the master effects,
   sound definitions, track selections and mixer events with their visibility,
   interpolation, position and value. Match percussion references to their
   instrument definitions before comparing their meaning.
5. Run `prek run --all-files` for the automated Go and pinned-consumer checks.
   The separate capability probe has a different fixture inventory. Its counts
   cannot be substituted for native pair counts.

The audit covers stored rendering settings, score structure and playback
instructions. It does not establish identical page pixels, audio output,
plugin behavior, or behavior in another Guitar Pro build. No audio playback
was used for this comparison.
