# Semantic score model

The [Guitar Pro fidelity audit](guitar-pro-fidelity.md) gives native comparison results,
including the exact remaining automatic line breaks and playback checks.

`Score` is an alias for `Song`. The alias gives the model a semantic name
without a second writable object tree. Existing callers can continue to use
`Song`.

The model covers Guitar Pro import and GP8 export. It does not cover AlphaTab
rendering, synthesis, or other file importers.

The semantic matrix traces each public field, GPIF wire field, source dispatch,
and public enum member to an executable case. Each case records its stage,
format, value shapes, evidence role, and evidence source. Structural schema
evidence proves XML shape only. It cannot close a semantic behavior obligation.
Enum discovery uses Go type information across the package, so inferred
constants and aliases cannot bypass the matrix. Every exported member name has
its own executable obligation, even when two members have the same value.

A `supported` capability stage has one closure claim in the semantic matrix.
The claim selects one typed source, one non-default value, one stage, and one executed obligation.
The case emits the claim identity at the exact assertion site.
An export receipt binds its primary, wire, and report assertions in one claim context.
Independent evidence IDs run AlphaTab-gated callbacks that emit matching claim identities.
A structured limit names the pinned oracle, exact obligation, and source test.
The inventory rejects missing claims, duplicate claims, and claims for stages that are not supported.

## Processing stages

The parser uses these stages:

1. The container reader extracts the format data.
2. The format reader decodes source records.
3. The importer creates independent score occurrences.
4. `FinalizeSong` derives exact and legacy timing values.
5. `ValidateSong` checks the public result without mutation.

`FinalizeSong` is deterministic and idempotent. The parser calls the same
finalizer before it returns a score. A caller can call it after an authored
timing change.

`ValidateSong` checks format-independent invariants. GP8 export uses a separate
capability check because a valid score can exceed one target format.

String tuning pitches must be within MIDI 0 through 127, and the number of
strings must fit the public signed string-number field. GPIF import rejects
malformed tuning tokens instead of returning a shortened tuning. Validation
checks main-note and grace-note pitches with their effective tuning, fret,
capo, and sounding transposition. GP8 preflight also checks the target pitch
after omitting an independent sounding transposition.

Authored string and grace frets must be nonnegative. The GP3/GP4 legacy dead-grace
marker is an exception: `Fret == -1`, `IsDead == true`, and `ExactFret == nil`
represent an unspecified dead fret, not a pitched note. This marker remains
accepted. Other negative legacy grace frets and negative `ExactFret` values are
invalid, including on dead graces.

The GP7/GP8 ZIP reader bounds the uncompressed data it reads: `score.gpif` is
limited to 16 MiB; `BinaryStylesheet`, `PartConfiguration`, and
`LayoutConfiguration` are each limited to 1 MiB; and an enabled local backing
audio member is limited to 256 MiB. Oversized members return an error, including
an oversized layout configuration. These are parser resource limits, not Guitar
Pro format limits.

The GPX reader also limits BCFZ decompression output to 256 MiB and caps the
aggregate extracted file data at 256 MiB. Both limits apply to the container's
uncompressed data.

### Container and expansion limits

GPIF input and GP8 preflight share a 16 MiB XML limit, a 4,096-staff limit
and a 1,048,576 occurrence limit for expanded references and staff measures.
GPIF input accepts a single XML root up to 128 levels deep. GPX containers
and local backing assets are each limited to 256 MiB. Local asset paths must
be relative ZIP paths and cannot shadow the score or configuration files.
GP8 preflight rejects invalid XML characters before writing an archive.

## Ownership and compatibility

The hierarchy is `Score -> Track -> Staff -> Measure -> Voice -> Beat -> Note`.
Each parsed beat and note is an independent occurrence. Reused GPIF definitions
do not share mutable effect data.

`Beat.Lyrics` is the ordered, beat-scoped authored lyric sequence. It is
independent from `Beat.Text`, `Track.Lyrics`, and `Song.Lyrics`. Nil means that
the GPIF `Lyrics` element was absent; a non-nil empty slice preserves an
authored empty element. Direct public edits are authoritative for GP8 export.
Each parsed occurrence owns independent lyric storage, even when multiple
voices reference one GPIF beat definition.

`Beat.DeadSlapped` is the independent authored beat-level dead-slap marker.
GPIF presence is authoritative regardless of element text. A note-free marked
beat imports with `BeatStatusNormal`; an ordinary note-free unmarked beat
imports as `BeatStatusRest`. Direct edits to the marker control GP8 output and
do not rewrite `Beat.Status`, add notes, or change note kinds and tap/slap/pop
effects. GP3 through GP5 do not supply this marker. Explicit empty beats retain
their existing GP8 normalization to rests.

`BeatEffects.Golpe` is the sole authority for an authored beat-level golpe.
`GolpeTypeThumb` and `GolpeTypeFinger` preserve the two GPIF spellings, while
`GolpeTypeNone` represents source absence. Direct edits control GP8 output and
do not change the beat's notes or its other techniques. Each parsed occurrence
owns its value even when several score positions reuse one GPIF beat definition.
GP3 through GP5 have no golpe source record.


`Marker.Letter` and `Marker.Text` preserve the independent GPIF section fields.
A nil `MeasureHeader.Marker` means no section. A non-nil empty marker preserves
an authored empty section. Import initializes `Marker.Title` from nonempty text,
then from the letter. While the parsed title is unchanged, letter and text edits
are authoritative. A changed parsed title overrides text and preserves the letter.
Conflicting simultaneous title and text edits receive `gp8.normalize.section-title`.
For a programmatic marker, nonempty letter or text is authoritative. A title-only
marker exports its title as text. GP3 through GP5 supply only this legacy caption.
Reconciliation does not mutate the marker. When a section letter or text
contains one CDATA node on its own line, the reader ignores surrounding
indentation and retains whitespace inside the node. Mixed content is unchanged.

`Track.ShortName` is the independent authored abbreviation. Nil means the GPIF
field was absent. A non-nil value preserves exact text, including an empty string.
Direct edits control GP8 output without changing the full name or truncating text.
Each parsed track occurrence owns its pointer. GP3 through GP5 have no authored
short-name field.

Pinned AlphaTab derives an empty short name from the full name during finalization.
When that derived name differs, GP8 reports `gp8.omit.short-name-consumer-empty`
and retains the authored empty text. Raw importer evidence does not establish final
consumer preservation. Section fields and nonempty short names preserve Unicode,
XML-sensitive characters, CDATA terminators, and internal carriage returns.
Carriage returns use decimal character references to prevent XML line-ending normalization.
The GP8 writer encodes boundary spaces in escaped character data as decimal
references. AlphaTab 1.9.0 decodes these after stripping formatting whitespace.

`Track.Staves` preserves all staff data. `Track.Measures` and `Track.Strings`
are compatibility views of the first staff. A non-nil compatibility slice is
the authority for staff 0. This rule applies to finalization, validation, and
GP8 export. Clear the matching compatibility slice before you replace staff 0
directly. Later staves are always authoritative and remain independent.

`Track.Number`, `MeasureHeader.Number`, and `Measure.Number` are one-based
ordinals. Fields whose names end in `Index` are zero-based references.
`Staff.CapoFret` is the non-negative authored capo fret and is the authority for
each staff. `Track.CapoFret` is the legacy first-staff compatibility scalar. On
a parsed score, direct staff edits are authoritative while the track scalar is
unchanged. Changing the parsed track scalar applies that value to every staff
at export; if both views changed, the legacy track edit wins. For a
programmatic score, any nonzero staff capo makes the staff values authoritative.
When every staff capo is zero, a nonzero legacy scalar applies to every staff.
Export computes this reconciliation without mutating the authored score. Tuning
values are absolute MIDI note numbers for open strings. `Staff.TuningName` is
the independently authored tuning label. `Staff.Strings` remains the sole
authority for pitches and string order, and `Staff.CapoFret` remains the capo
authority. Editing a label never recalculates or changes those values. GPIF
track-level tuning labels initialize every staff. A staff-local `Label` element,
including an explicitly empty element, overrides that inherited label; a
staff-local tuning property without `Label` keeps the inherited name. GP3
through GP5 do not author a tuning label, so their imported value is empty.
GP8 retains hidden tuning labels and uses CDATA for label text. Through GPIF
revision 12021, numeric instrument families map to their GP8 names.
The nested GPIF tuning `Flat` marker sets the staff spelling preference for
open strings. GP8 export mirrors it to `TuningFlat` even after label edits.
Guitar Pro ignores the companion flag by itself. Binary imports derive the
preference from the full tuning of recognized guitar and bass presets.

`Staff.PartialCapo` owns the partial capo independently from `Staff.CapoFret`.
Its `Offset` is a non-negative fret offset from the resolved whole capo.
Its `Strings` slice follows public string order, from the highest string to
the lowest string. Each flag selects that string. GPIF stores these flags
in reverse order. Nil means that no partial-capo properties were authored.
An explicit zero offset or all-false selection remains distinct from absence.

Native Guitar Pro evidence establishes the units and string order. Whole capo 2
and partial capo 5 in the tuning dialog produce `CapoFret=2` and
`PartialCapoFret=3`. The dialog identifies strings 1 and 4 for wire flags
`001001`. Separate single-string controls and native MIDI confirm this mapping.
The tuning tooltip uses reversed string labels, so the receipt uses the dialog
and MIDI sequence as its references.

A partial capo changes only selected open-string notes (`Note.Value == 0`).
Fretted notes retain their fret pitch plus the whole capo. Direct edits to
`Offset` or `Strings` control export without changing tuning or note frets.
GPIF import creates separate mutable partial-capo data for each staff occurrence.
The public model rejects negative offsets and masks whose length differs from the
resolved export tuning. `Track.Strings` compatibility edits can change the first
staff's tuning. Edit its `PartialCapo.Strings` to match the new string count.
Validation and export do not resize an authored mask.
Native files can retain six zero flags on another tuning when the offset is zero.
Import replaces that inactive placeholder with one false flag per actual string.
`GPIF.Staff.PartialCapo.InactiveFlags.Normalized` reports this source normalization.
Other mismatched masks remain errors.

Older GP7 files can store `<Flags>0</Flags>` instead of a `Bitset`.
Zero imports as an all-false selection. Nonzero integer flags have no verified
string-order mapping and return an explicit unsupported-mapping error.
GP8 export uses the verified `Bitset` representation.

A complete staff-local partial-capo record overrides the track default.
Track defaults are checked against track tuning; local records use staff tuning.
Without a local override, an active inherited selection must match the staff tuning.
The inactive zero-placeholder normalization also applies after inheritance.
When GP3–5 or an implicit GP6 tuning has no partial capo, GP8 receives a
zero bit for each string. An authored mask takes precedence.
Malformed local payloads remain errors.
Imported spelling receipts depend on the partial offset applied to that note.
Inactive configurations and nonzero frets do not invalidate unchanged spelling.

Guitar Pro 8.1.5 build 31 refuses a partial fret less than the whole capo.
The zero-offset control retains the whole-capo pitches. A negative wire offset
is an invalid experiment, not a supported below-whole value. The acquisition
receipt records that finite limit instead of a missing-authoring-access claim.
Pinned AlphaTab ignores partial-capo properties. Native GPIF and MIDI evidence
therefore establish preservation independently from that reference limitation.

GPIF master-bar references list bars by track, then by staff. An interior `-1`
voice reference keeps an empty voice slot. A bar-level `-1` replaces one whole
track. The parser reports a short, long, or misplaced bar list as invalid data.

GP8 export preserves each staff's tuning and capo. It reports non-default legacy
fret counts, connection ports, twelve-string flags, and banjo flags as
omissions. It also reports a custom line count on a pitched staff. Percussion
staff line counts remain supported.

GP3 through GP5 fret counts must fit the public `uint8` range, 0 through 255.
The readers reject unrepresentable source integers before conversion. This error
identifies the public model limit; it does not define Guitar Pro syntax.
Pinned AlphaTab skips the binary field and writes GPIF fret count 24.
No retained target value or standalone twelve-string/banjo flag supports a broader claim.
The three existing omission codes remain independent, including strict-policy allowances.

GP5 RSE instrument integers must fit the public signed `int16` range, -32768 through 32767.
The four GP5.1 integer fields and the first three GP5.0 fields receive checked conversion.
GP5.0 keeps its signed-short effect number and one padding byte.
Negative identifiers, including -1, remain opaque signed values.
GP8 retains the existing master-RSE, track-RSE, and UseRse omission reports.
Each nonzero leaf independently triggers its parent report; a present zero-valued EQ knob still has authored slice shape.
Zero scalars and absent or empty knob slices do not create an RSE loss.
Pinned AlphaTab skips binary RSE banks and projects GPIF channel strips to ordinary balance and volume.
These limits do not change MIDI, TrackSound, or volume-automation contracts.

`Staff.DisplayTranspositionPitch` is the staff-authoritative notation offset in
semitones. For legacy GPIF `PartSounding`, `TranspositionPitch` initializes the
display offset while `NominalKey` independently derives each staff's effective
key; `Neutral` means no key offset. GPIF `Transpose` takes precedence over both
legacy values when present. Conflicting legacy values receive scoped lossy
diagnostics. `MeasureHeader.KeySignature` remains the concert and wire
authority, while each staff's `Measure.KeySignature` retains its effective
displayed key. Editing a staff offset changes export without rewriting tuning,
string, fret, or the concert key. GP8 stores one coupled display/key offset per
track, so export reports an independent effective-key combination and a
differing later-staff display value. The independent key uses the existing
`gp8.normalize.measure-key-authority` report. Percussion consumers reset the
display offset, which is also reported.

`Staff.TranspositionPitch` is the independent sounding offset. Sounding MIDI is
the open-string, capo, and fret pitch minus this value. The field never rewrites
those authored values. GP8 GPIF has no sounding-offset destination, so every
nonzero value is reported as omitted. Source octave and chromatic components are
combined with checked signed 32-bit arithmetic before they enter the model.

GP8 export preserves the selected MIDI program, primary and effect channels,
volume, balance, mute state, solo state, sound definitions, and sound changes.
During import, melodic channel allocation skips channel 10 on every port.
Tracks retain shared channel bindings, including a primary and effect channel
with the same number. Each track has independent mixer settings.
`Song.Channels` retains all authored legacy channel-table slots, including
invalid sentinel program values. Program validation is reference-aware: an
unused slot does not invalidate the score or block export, while every track
that selects a slot requires its program to be within 0 through 127. Export and
validation do not rewrite either selected or unused program values. Percussion
channel selection keeps its existing import normalization to program zero.
`MidiChannel.Bank` and `TrackSound.Bank` use the combined MIDI bank range 0
through 16383. GPIF sound `MSB` and `LSB` values must each fit 0 through 127.
The first explicit `TrackSound` owns the initial program and bank; import mirrors
those values into the channel. When a track has no explicit sound table, the
channel supplies the GP8 sound fallback. Guitar Pro starts an unedited GP5
bank at zero. The channel retains the source byte and export reports
`gp8.normalize.gp5-midi-bank`. A changed channel bank or explicit sound
takes precedence. Export reports a normalization if an
explicit first sound conflicts with its channel mirror. Sound automations keep
their authored order, including multiple bank-and-program changes at one score
position. GP8 reports the remaining legacy effect controllers as one scoped
MIDI omission. It also reports each legacy master or track RSE record as one
scoped omission. The RSE tests assert every descendant covered by those parent
reports.

`Track.Sounds` retains each authored definition independently of its MIDI
program. The GPIF reference key contains the path, name, and role. Distinct
definitions can share one program. `SoundAutomation.Sound` is an index into
that slice. When you reorder definitions, remap the indices to preserve each
selection.

The first definition supplies the base program and bank; the channel supplies
them only when no definitions exist. An explicit event at bar zero and position
zero supplies the opening selection. It does not rewrite the first definition
or channel mirror. Multiple opening events retain their authored order. A
conflicting channel mirror receives `gp8.normalize.sound-authority`.

GP8 writes track names, sound names, and sound labels as CDATA when possible.
Guitar Pro reads plain sound-name text as empty. Native reopening preserves
the corrected names and a label with XML-sensitive characters and Unicode.
This evidence establishes text preservation, not playback correctness.

Pinned AlphaTab exposes the base program and instrument events but does not
retain a public named sound table. Consumer evidence covers event count, order,
position, program, text, and interpolation. Exact wire references and Go
reimport establish the named identities. The existing Hidden consumer
limitation remains explicit.

`SoundAutomation.Position` supports finite values from 0 through 1 in every
bar. Bar zero also supports opening preroll from -0.125 up to zero. This
bounded public contract includes the GP7 grace fixture; it does not define a universal
GPIF limit. Validation and GP8 preflight reject earlier preroll, negative
positions in later bars, and non-finite positions.

Positions are bar ratios in the public API. GPIF Sound positions use quarter-note
units: multiply the ratio by numerator × 4 / denominator on export and divide
on import. Other automation types retain their existing wire units. The GP7
grace fixture has wire position -0.125 and public position -0.03125 in 4/4.

Direct edits to the position and sound reference control GP8 output. Export
retains each value and the slice order, including equal positions and preroll
events after position-zero events. It does not move events to zero or modify
the authored records.

GPIF `AudioEngineState` maps `RSE` to `Track.UseRse` and `MIDI` to false. An
unknown engine state produces an unknown-syntax diagnostic.

`InitialTempo` is the fractional authored value. `Tempo` is its legacy integer
projection. When an opening automation identifies the stale value, an edit to
either representation wins and produces a normalization report. This includes
an exact edit that keeps the same rounded integer. Only an event at bar zero
and position zero supplies the opening tempo. A later event leaves the
opening default at 120 BPM. GP5 opening labels and old-format chord names
exclude their embedded byte length. An overlong fixed-width string stops at
the field boundary and excludes trailing NUL padding. GPIF tempo and
sound automations preserve authored order, interpolation, text, and per-event
visibility. `Hidden` uses an inverse flag so the zero value keeps the historical
visible default for programmatic callers. `Song.TempoName` remains the
compatibility authority for the opening tempo label; clear it to edit that label
through `TempoAutomation.Text`. Conflicting nonempty labels cause
`gp8.normalize.tempo-label-authority`. GP8 preserves the automation wire values. The
pinned consumer does not retain hidden visibility on the instrument automation
it derives from a sound record, so export reports that specific omission.

`Song.HideTempo` supplies visibility when GP8 synthesizes an opening tempo
at bar zero and position zero. GP5.1 preserves the raw hidden flag but
Guitar Pro shows the opening mark. Export reports this as
`gp8.normalize.gp5-opening-visibility`. The first explicit opening event, wherever it
appears in authored order, owns visibility. A disagreement with `Song.HideTempo`
produces `gp8.normalize.tempo-visibility-authority`; strict preservation requires
an explicit allowance. GPIF import initializes the compatibility flag from that
opening event. To edit visibility on a parsed GPIF score, update its opening
`TempoAutomation.Hidden` and matching `Song.HideTempo`. Export does not mutate
either view.

Guitar Pro opens GP3–5 headers above 360 BPM at 120 BPM. Export reports this
normalization and keeps the original model value. Explicit edits take priority.
GP5.1's hide-tempo flag survives through the synthesized event;
pinned AlphaTab discards that legacy source flag but retains GPIF visibility.

`Song.VolumeAutomations` owns the channel-strip volume events. Direct edits
control GP8 output. The writer retains track ownership, bar, position, value,
linear flag, and event order within each track, including equal positions.
GPIF groups events by track, so Go reimport groups the public slice by track.
Cross-track interleaving has no playback meaning and is not retained.
For an isolated change or a delayed first event, GP8 needs a starting level. The writer
uses the track's initial controller, retaining the exact imported level until
the controller is edited. Clearing the events removes that starting point.
Visible events at the start remain independently editable.

Pinned AlphaTab ignores these channel-strip events. Export reports each event
with `gp8.omit.volume-automation-consumer`; strict preservation requires an
explicit allowance. This contract follows the accepted revision of issue #59.
Legacy beat-local changes use the mix-table projection contract below.

GP3–5 import promotes beat-local mix-table tempo, program, volume, and balance
changes into `TempoAutomations`, `Track.SoundAutomations`, `VolumeAutomations`,
and `PanAutomations`. These collections own later edits and clearing. Retained
raw records do not replay cleared events. Program changes retain the selected
MIDI bank and use explicit generated sound definitions. Balance values use the legacy 0..16 scale and become values divided by 16.
Volume uses Guitar Pro’s native channel-strip conversion table for all 17 values;
for example, legacy volume 12 becomes gain 0.56. The native sweep is recorded in
`conformance/capabilities/evidence/guitar-pro-repair.json`. Instantaneous legacy
changes use step interpolation (`Linear=false`).
Binary all-tracks volume and balance changes target the master fader
(`Master=true`, `Track=0`). GP8 stores them in the fourth master effect (anonymous or `I01_VolumeAndPan`) as
`DSPParam_00` and `DSPParam_01`. Track zero has its own independent timeline.
Binary transitions start at 0.5 and interpolate to the target over the following
beats. Guitar Pro clips the endpoint to the last available boundary. If a change
lands on the endpoint, the endpoint moves back by 0.0001 bar when space allows.
All-tracks program changes expand to each target track.
Tempo changes are score-wide. GP5 imports use only the first voice for
tempo, instrument, gain and balance changes. Secondary voices retain the
source records and contribute sound definitions without switching patches.
GP3–5 program changes use the native patch name, display label and path.
GP6 preserves track pickup selection, volume and tone. It orders patches by
name and resolves visible selections against the resulting table. Repeated
bank changes remain explicit even when they select the same sound.
When a legacy track has multiple patches or explicit changes, import materializes its opening
selection unless a sound is already selected at or before the start.
Returning to the initial legacy program and bank reuses that definition.
The binary master strip starts with bypassed compressor, reverb and EQ,
followed by the volume and pan effect with hidden levels 0.76 and 0.5.
GP3–5 tracks carry hidden opening gain and pan even without later events.
On GPIF import, the first hidden non-linear step at the origin matching
the strip level represents its initial state. Export preserves its precision
until the channel controller changes. Visible points, ramps and independent
values remain authored automation. A hidden independent step stays hidden
while its original position, value and interpolation are unchanged.

For programmatic raw changes, GP8 projects events in an isolated copy.
All-tracks raw levels expand to each track. Use the typed collections for
master changes and explicit ramp endpoints. Positions
come from authored durations, including tuplets, instead of cached beat starts.
Explicit collection events at the same position take precedence. Equal values
are not duplicated; conflicts report `gp8.normalize.mix-table-<controller>-authority`.
Explicit tempo and sound slice order remains intact; raw events follow score
traversal order. Gain and pan events stay chronological within each track, with
stable order at equal positions. The exporter never changes the input score.

Guitar Pro reopening preserves the simultaneous regression events at their
authored positions. Its sound dialog shows tick 481, one quarter note into the
bar. The repaired export retains all 12 notes, and native MIDI preserves their
onsets, pitches and durations. Native saves confirm step interpolation and
volume 0.56. The pinned
consumer retains tempo timing, ignores channel-strip gain and pan events, and
attaches positive-position sound events to the first beat of their bar.
`gp8.normalize.sound-automation-consumer-position` reports that timing change
for each affected sound event. The complete GP3 regression requests program 73
at tick 960; pinned GP8 playback applies it at tick 0. This remains a consumer
limitation, separate from the exact GPIF and Go position.

Chorus, reverb, phaser, and tremolo each receive a named mix-table omission with
the exact value, duration, and all-tracks flag. Unprojected transition durations receive separate per-controller omissions.
RSE fields and engine switches also have separate reports. GP8 does not infer
proprietary RSE processing or synthesize audio. Empty raw records and orphaned
tempo labels have explicit omissions. These limits keep mix-table export partial.

`Song.PanAutomations` owns authored pan events independently from static channel
balance. `Value` uses 0 for left, 0.5 for center, and 1 for right. GPIF
`DSPParam_11` uses these units. Legacy mix-table balance values use 0 through
16. Import divides them by 16 and uses step interpolation for instantaneous changes.

Events must use valid track and bar indexes and finite positions and values
within 0 through 1. Each track's events must be chronological. Equal positions
retain their authored order. GPIF groups events by track; cross-track slice
interleaving is not retained. Clearing or editing the public slice controls
export, without changing initial `MidiChannel.Balance`.

Legacy import expands an all-tracks balance event to each track. Its raw
mix-table record remains available with transition duration and ownership flags.
That record does not override later edits to `PanAutomations`. The remaining
per-controller mix-table reports cover unrepresented metadata and transitions.

GP8 retains pan events in GPIF and Go reimport. Pinned AlphaTab ignores these
channel-strip events. Each event receives `gp8.omit.pan-automation-consumer`;
strict export requires that allowance. Original legacy Balance events provide
a positive consumer control, but GP8 export remains partial.

`Measure.SustainPedals` is the ordered sustain-pedal sequence for that track's
first staff and measure. GPIF reference 1 maps to `SustainPedalTypeDown`, and
reference 3 maps to `SustainPedalTypeRelease`. If a down state continues into a
bar with no explicit marker, import derives one `SustainPedalTypeHold` marker at
position 0. A hold is valid only in that canonical form. Marker positions must
be finite, within 0 through 1, and strictly increasing inside a measure. GP8
writes down and release records in public order and skips derived holds; the
consumer reconstructs the hold from the surrounding pedal state. Validation follows
each transition in order. After a Release the same bar can contain another
Down, including when the pedal was down at bar entry. A second Down without
an intervening Release is invalid. Pedal playback links and
GP3 through GP5 storage are outside this contract.

A score must have a valid opening tempo from `Tempo`, `InitialTempo`, or an
automation at bar zero and position zero. A later automation does not supply
the missing opening value.

GP3–5 guitar, bass, contrabass and banjo programs initialize a display
offset of −12 on import. The staff field owns subsequent edits. Sounding
pitch stays independent.

GP3–5 store four ports of sixteen MIDI channel records. Both track channel
references are one-based within a port. Import flattens each pair to zero-based
public channel numbers. A repeated binding copies the original program and
mixer values before applying track-specific effects and GP5 bank selection.

GP8 has one playback-state value and one MIDI port per track. The primary
channel supplies the port; each channel keeps its local number modulo 16.
Differing ports receive `gp8.normalize.effect-channel-port`. Mute takes precedence
when mute and solo are both true, with `gp8.normalize.playback-state`.
Strict preservation rejects each conflict unless its exact code is allowed.
These decisions do not mutate the authored channel numbers or playback flags.

Export also reports a default binding for an unbound track.
String numbers are canonical positions in tuning order. Export reports any
authored number that differs from that position. The ZIP reader restores track
visibility from `LayoutConfiguration` when that record is present.

The existing integer timing fields remain compatibility projections.
`ExactStart` and `ScoreTime` preserve fractional score ticks. The exporter
quantizes values only at a target boundary.

`BendPoint.ExactOffset` preserves a bend or whammy's authored GPIF position as a
percentage from 0 through 100 when the legacy 0-through-12 `Position` cannot
represent it. A programmatic non-nil exact offset is authoritative; nil falls
back to `Position`. On an imported point, the exact offset remains authoritative
while `Position` is unchanged. Editing `Position` makes the legacy view
authoritative, including when both views changed, and export reports that
conflict. Binary bend and whammy offsets are checked on their native 0-through-60
scale before conversion. Bend heights retain their existing whole-semitone
projection. The same authority applies to beat whammy curves.

`BendEffect.PlaybackPoints()` returns an independent curve that includes
the start of an imported terminal hold. Standard gestures keep their two
compatibility endpoints in `Points`. Editing the time or height of either
endpoint replaces that hold with the edited gesture.

`Beat.BarreFret` and `Beat.BarreShape` are the paired authority for an authored
beat-level barre mark. A nil fret must use `BarreShapeNone`; a present checked
fret must use `BarreShapeFull` or `BarreShapeHalf`. Direct edits to either field
are authoritative, and validation rejects incomplete pairs before GP8 export.
These fields are independent from `Chord.Barres`, which describes fingering
ranges inside a chord diagram.

`BeatEffects.Stroke.Kind` distinguishes a GPIF `Brush` property from an
`Arpeggio` element. `KindNone` with a non-none direction retains the historical
programmatic behavior and exports as an arpeggio. `Duration` remains the
note-value denominator compatibility view; the supported values 1 through 128
convert to `3840 / Duration` ticks, while zero requests the target default.
`ExactDuration` preserves the authored
960-PPQ tick count, including GPIF XProperty `687935489`. A nil exact value
preserves source absence. On an imported stroke, exact timing owns export while
the compatibility duration is unchanged. Editing `Duration` makes that view
authoritative, including when both views changed; clearing `ExactDuration`
also falls back to `Duration`. Export computes this reconciliation without
mutating the score. GP8 can store integral values from 0 through 2147483647;
fractional or larger exact values receive a brush-specific omission report.
GP3 through GP5 stroke codes 1 and 2 map to 30 ticks, followed by 60, 120, 240,
and 480 ticks for codes 3 through 6.

## Authored values and loss

The model preserves ordered grace effects, staff ownership, chord scope,
percussion articulation identity, fractional tempo, and exact duration ratios.
Registered conformance fixtures cover the supported feature slices. Focused
regression tests cover chord scope, fractional tempo, and checked boundaries.
The generated conformance ledger identifies partial projections that remain.

`ParseWithOptions` reports source data that the model cannot preserve. Strict
parse mode rejects selected diagnostic kinds. The default `Parse` function
keeps its permissive behavior.

`PreflightExport` reports target changes before serialization. A strict export
policy rejects normalized or omitted values unless its code is in the explicit
allowlist. `ExportReport.Entries` remains occurrence-level and keeps locations
and reasons. `ExportReport.Summary()` returns a fresh slice sorted by code,
feature, and disposition, grouping only exact matches of those three fields;
locations and reasons are intentionally omitted from counts. A strict-policy
`ExportLossError` keeps refused occurrences in `Entries` and includes stable
refused-code counts in its error text.

`Song.Author` is the GPIF `Music` value. `Song.Writer` is the separate legacy
binary credit. For a GP3–5 source, GP8 uses the writer as the tab credit when
`Transcriber` is empty. An explicit transcriber wins. A conflicting writer or a
separate programmatic writer has no second destination and reports `gp8.omit.writer`.
GP8 preserves a joint `WordsAndMusic` credit and the original individual fields
until either effective credit changes. Editing either exports the two public
values independently. Equal binary credits also populate the joint field.

`Version` records source-format provenance. GP8 output uses the writer version.
Export reports this version change as a normalization. Clipboard ranges are
binary source data, so GP8 export reports them as omitted.

Measure headers own key and triplet-feel values during GP8 export. Non-default
legacy values on `Song` produce normalization reports. Embedded newlines in one
notice item also produce a report because GPIF stores one newline-separated
text value.

GPIF key modes accept the exact `Major`, `major`, `Minor`, and `minor`
spellings; an absent or empty mode defaults to major. An unknown spelling keeps
permissive parsing compatible by projecting to major and produces an explicit
unsupported-feature diagnostic, so strict parsing can reject it. The accidental
count and mode remain independent on every adjacent measure header. GP8 writes
the canonical `Major` or `Minor` spelling.

`MeasureHeader.FreeTime` preserves the GPIF marker on its exact master bar.
The marker is present or absent independently on every bar; it does not inherit
and it does not replace the numeric `TimeSignature`. Finalization therefore uses
the exact notated meter length for every non-pickup bar, even when a free-time
bar has empty, shorter, or longer voice content. Only the existing opening
`Song.Anacrusis` rule uses content length. GP8 writes `<FreeTime>` only when the
flag is true. GPIF defines this as element presence, so even a source spelling
such as `<FreeTime>false</FreeTime>` means true.

`Note.ShowStringNumber` requests an explicit string-number display on its exact note.
It is independent from string identity, fret, pitch, and tuning. Direct edits control GP8 output.
GPIF requires an `Enable` child for true; its text is not a boolean value.
An absent property or a property without `Enable` means false.
Reused note definitions produce independent display flags on each occurrence.

`Staff.NotationSettings` owns standard, tablature, slash, and numbered-notation requests.
Each parsed staff receives independent mutable settings when PartConfiguration supplies its track group.
Without a group, nil uses the legacy `Track.Settings` standard/tab flags and false for slash/numbered.
The implicit percussion fallback uses standard notation without tablature.
GP5 uses track bit 0x08 for multitrack visibility. Bits 0x02 and 0x04
independently mark twelve-string and banjo tracks. The staff display flags
control standard notation and tablature.
GP3 and GP4 retain their existing legacy defaults.

For parsed settings, an unchanged `Track.Settings.Notation` or `Tablature` leaves that staff field authoritative.
Changing either legacy flag overrides only that field on every staff during export.
A simultaneous conflict uses the changed legacy flag. Slash and numbered requests remain independent.
For programmatic settings, a non-nil staff value controls all four flags.
Clearing a staff pointer restores the compatibility fallback. Export does not mutate either view.

GP6 and ZIP import read the bounded PartConfiguration view/group records and reject truncated lengths.
The first score view maps one group to each corresponding track; missing groups leave their tracks unchanged.
The pinned consumer applies that group's flags to every staff in its track.
Zero source flags select standard notation. GP6–8 track visibility follows the first
score view in LayoutConfiguration regardless of zoom. Guitar Pro reads one
visibility byte per track even when PartConfiguration lists fewer groups.
A missing visibility byte in a short view hides that track. GP8 export keeps the six bytes
for zoom, view mode and cursor from an imported layout. Track visibility
edits replace the group flags independently. GPIF `ScoreZoomPolicy` and
`ScoreZoom` carry the exact saved magnification. The binary zoom index alone
cannot represent a custom scale. GP7's `MultiVoice` flag can end with a
literal greater-than sign. GP8 receives the numeric flag without that suffix.

GP8 writes the first staff's resolved configuration for its track.
Distinct track configurations survive exact pinned consumption, including slash and numbered notation.
The consumer cannot retain different configurations on two staves within one track.
Each differing later-staff flag receives its own `gp8.omit.staff-*` report and exact staff location.
An all-false first-staff configuration receives `gp8.normalize.track-view` because the consumer enables standard notation.
Explicit percussion tablature follows the GP5 staff flag or GP6–8 PartConfiguration group.
Strict preservation requires every applicable allowance. These limits remain open under #86, #92, and #106.

`Beat.Slashed` is the independent authored beat-level slash mark.
GPIF element presence means true, including a literal false text value.
Direct edits preserve note count, notes, tuning, and beat status.
The mark neither enables staff slash notation nor inherits that preference.

GP8 stores track visibility outside GPIF. The writer reports other non-default track and
beat display settings. It also reports page setup, marker color, voice direction,
and line-break data that it cannot emit.

`MeasureHeader.BeamingRules` is the optional authored custom grouping on one
exact master bar. It owns its duration denominator and one through 32 positive
group sizes; it does not inherit from adjacent bars or derive from
`TimeSignature.Beams`. Supported denominators are 1, 2, 4, 8, 16, 32, 64, 128,
and 256. A group size is limited to 2,147,483,647. GPIF trailing zero group
properties are padding and are removed during import; a zero before a later
positive group is invalid.

`Beat.BeamingMode` is the canonical connection from that beat to the next.
`Beat.InvertBeamDirection` and `Beat.PreferredBeamDirection` are independent
authored overrides. GP5 stores connection flags on the following beat, so import
moves them to the previous beat while retaining the raw `Beat.Display` fields.
Bit 0x01 selects split and 0x05 selects merge. Bit 0x04 on its own and
the secondary break byte leave grouping automatic.
The GP5 stem flags 0x02 and 0x08 together invert the automatic direction.
A single flag remains in the raw display data. Neither sets an explicit direction.
GPIF applies primary and secondary beaming XProperties in source order. A later
primary split or merge replaces an earlier secondary split; a later secondary
split replaces merge but does not replace primary split.
GP7 marks explicit transposed stems with `TransposedPitchStemOrientationUserDefined`.
GP8 exports those stems with `UserTransposedPitchStemOrientation`. Automatic
directions remain automatic unless the caller changes the preferred direction.
Known beaming and brush-duration XProperty IDs are accepted and preserved.
Malformed or orphan brush timing receives scoped invalid-data diagnostics.
Only future or otherwise unhandled IDs remain explicit unknown syntax.
After import, edits to the canonical fields are authoritative; the legacy fields
do not reconcile back into them. GP8 writes the canonical fields and reports
each non-default legacy-only display field separately. An attached grace beat stores its stem
orientation in `GraceEffect.PreferredBeamDirection`. Direct edits control both
GPIF stem fields independently of the main beat. Each note of a grace chord
must agree on the direction. Conflicts and undefined values fail validation.
Additional beat-wide effects such as beam inversion or a slash mark require the original standalone beat when no grace field can
represent them.

Master bars own key, meter, and double-bar output. A non-default compatibility
value on `Measure` produces a normalization report when it conflicts with its
header.

GP8 retains an authored final `DoubleBar` element. Pinned AlphaTab clears that
flag and resolves the terminal bar line to `LightHeavy`. A legacy explicit
`LightLight` line therefore changes after export. This is a consumer loss,
not an equivalent projection. Preflight reports
`gp8.omit.double-bar-consumer-terminal` at the final master bar. Strict export
requires that exact allowance. Nonfinal double bars retain their flag and
`LightLight` consumer line. The writer never deletes the authored final flag.

`MeasureHeader.Directions` is the complete authored set of navigation targets
and jumps. GP5 and GPIF import canonicalize it in `DirectionSign` order and
remove duplicates. `MeasureHeader.Direction` remains the legacy single-marker
view and receives the final marker in canonical order after import. On a parsed
score, an unchanged legacy pointer leaves `Directions`
authoritative. Changing the pointer replaces the set with that singleton, and
clearing it removes all directions; this rule also wins when both views change.
For a programmatic score, a non-nil `Directions` slice is authoritative, and a
nil slice falls back to `Direction`. Validation and GP8 export reconcile and
canonicalize these views without modifying the score. Navigation playback and
repeat traversal remain outside the library contract.

`Measure.ClefOctave` is the authored octave shift attached to that staff's clef.
It is independent from `Beat.Octave`, which applies only to its beat. The normal
first-staff `Track.Measures` compatibility rule applies to post-parse edits;
later staff measures remain independently authoritative.

`MeasureHeader.Fermatas` is the authoritative set of authored holds for one
master bar. Each `Fermata` keeps an exact measure-relative `ScoreTime` offset,
the Short, Medium, or Long symbol, and a finite non-negative length. Offsets
must be unique and earlier than the exact notated measure length. GPIF rational
offsets remain exact, including sub-tick values, and GP8 export writes the
reduced rational quarter-note position. A consumer can associate a fermata with
a beat at the same offset, but `Beat` does not contain a second mutable copy.
GP3 through GP5 fermatas and playback-duration stretching are outside this
contract.

GPIF retains each exact fermata offset. Pinned AlphaTab converts the rational
offset to a signed 32-bit tick through binary64 arithmetic. This conversion
can move fractional offsets and some whole-tick offsets. Export reports each
movement with `gp8.normalize.fermata-consumer-offset`. If two offsets collide,
`gp8.omit.fermata-consumer-collision` identifies the overwritten and replacing
fermata indices and the consumer tick. Strict preservation refuses these
reports unless the caller allows their codes.

GP8 export preserves master-bar key changes, meter values, section text,
repeats, alternate endings, triplet feel, and double bars. It preserves treble,
bass, alto, tenor, and percussion clefs, including 8va, 8vb, 15ma, and 15mb
clef shifts. It also preserves every navigation target and jump on a master
bar. It writes authored `MeasureHeader.BeamingRules`, but it does not write the
legacy `TimeSignature.Beams` compatibility array or header-local tempo. Export
reports each of these omissions. Import and export reject an invalid meter,
repeat count, or beaming boundary before a value can wrap to a smaller integer
type.

`MeasureHeader.RepeatStart` marks the start of a repeat section.
`MeasureHeader.RepeatCount` is the total number of passes displayed at the
repeat end, so a repeat displayed as `6x` has a count of 6. Zero means that the
measure is not a repeat end. Positive counts from 1 through 128 are supported.
GP3 and GP4 count offsets are decoded at the binary reader boundary; the public
model, GP5, GPIF, GP8 export, and AlphaTab comparisons all use total passes.

Duration arithmetic uses exact rational score ticks until it updates a legacy
integer field. The score starts at tick 960. Each voice starts at its measure
origin. A grace beat does not advance the regular beat timeline. A pickup uses
its longest staff content as its length, including an empty pickup. Repeated
finalization is idempotent.

GP8 preserves all supported note values, one or two dots, and tuplets through
the legacy 255 limit. If both legacy dot flags are true, GP8 emits two dots and
reports a normalization. The legacy 0:0 tuplet means 1:1. GP8 emits the
canonical representation and reports that normalization. Invalid durations
are rejected before export.

`Measure.SimileMark` preserves GPIF's one-measure repeat symbol and both halves
of its two-measure repeat symbol. The value belongs to each staff measure, not
the shared measure header, because different staves may repeat independently.
Unknown source text and undefined programmatic enum values are rejected.

A pitched note uses `String` 1 through the staff string count for a fret. A
`String` value of 0 makes `Value` an absolute MIDI note. Validation rejects an
invalid string, note kind, MIDI result, or duration percentage. It checks
both regular notes and pitched graces after tuning, capo and transposition.
A legacy dead grace with fret -1 keeps the raw byte in the model. GP8 uses
fret zero and the dead marker. Validation also reports
a tie destination without an earlier matching note. Export can keep that tie
because its origin can be outside an imported excerpt. Binary GP3–5 ties
inherit the most recent pitch in the same track, voice and string, including
earlier beats of the current bar. The search includes three preceding bars,
matching the pinned consumer. Without a match, the destination retains its
recorded fret. A sustained binary note carries palm mute, let ring and finger
vibrato through the tie.

GP5 can tie two staggered unison attacks back to a ringing fretted note.
The public model keeps both attacks. For the unedited open-string and
fretted pair, export sustains the ringing note through the intervening beats
and keeps both destinations on its string. The report identifies the change
as `gp8.normalize.gp5-ringing-unison`. Changing either attack or removing
the earlier let-ring instruction disables the projection.

GP8 preserves note pitch, string, dead-note state and complete tie markers.
Export reports a non-default `SwapAccidentals` preference.

`Note.DurationPercent` scales playback independently of beat rhythm. GP5 and
GPIF imports retain the source precision until the public value changes.
For GP5 the original ratio remains readable. Guitar Pro imports these notes
at full length. Export reports `gp8.normalize.legacy-note-duration` for an
unchanged non-default ratio. Changing the ratio requests a GP8 override.
GP8 writes a positive custom ratio in the note's `Duration` element. A ratio
of 1 uses the default length. Let ring takes precedence. Negative and
nonfinite values are invalid. Strict export reports
`gp8.omit.note-duration-percent` for zero or a custom ratio with let ring.

`Note.Playback` and `GraceEffect.Playback` own their GPIF audio settings.
`Offset` shifts attack and release in signed ticks at 480 ticks per quarter.
`Velocity` overrides the playback velocity (1–127). `RelativeVelocity`
adjusts gain in whole decibels. Zero clears each override independently.
Editing these fields leaves beat timing, dynamics and legacy velocities intact.
GP8 writes the dynamic before note references so Guitar Pro retains the gain.

GP3–5 derives beat dynamics from the first plain attack or compensates for the
articulation on the leading note. The raw note and grace velocities survive import.
An unedited binary grace plays one step softer, down to PPP. GP6 rests with
the default MF marking continue the preceding dynamic within the same voice.

`Beat.Dynamics` is the authored beat-wide value. GP8 uses it when it is set,
including on a rest. If it is zero, GP8 uses the first note velocity. GPIF has
one quantized dynamic for the complete beat, so export reports note velocities
that differ from the selected target dynamic. Direct edits to either field remain
authoritative. Export does not change their authored values.

Canonical velocity 47 is P, while 48 quantizes to P. Export reports a
noncanonical explicit beat value with `gp8.normalize.beat-dynamic`. It separately reports differing note
velocities with `gp8.normalize.note-velocity`, once per beat. Strict export
requires an allowance for each applicable code and returns no output otherwise.

GPIF has no independent per-note velocity destination. Text remains valid on rests.
GP8 changes an explicit empty beat to a rest and reports that normalization.
A GPIF rest marked `PlaceHolder` keeps its duration and gray display on export.
Changing the beat to a sounded note or dead slap suppresses the rest marker.

`Beat.Legato` preserves the authored GPIF beat-level origin and destination
flags. The pointer is absent when the source has no `Legato` element. Every
parsed occurrence owns an independent record, including occurrences created
from one reused GPIF beat definition. Origin-only and destination-only records
are valid excerpt boundaries. The library does not derive missing endpoints or
reuse hammer and slide fields for this relationship.

GP8 writes both authored
attributes. The pinned consumer retains origins and derives each destination
from the preceding origin. Export reports each destination mismatch, including
excerpt boundaries and edits, with `gp8.omit.legato-consumer-destination`.
Strict preservation refuses that loss unless the caller allows the report code.
The same rule applies across adjacent bars within one staff and voice.
An exported grace beat precedes its owner and has no legato origin.

GP8 preserves every beat fade, hairpin, octave, stroke kind and direction, and integral
exact stroke timing from 0 through 2147483647 ticks. `BeatStroke.Duration` is a
note-value-denominator compatibility view, while `ExactDuration` retains the
authored tick value and source absence. Imported exact timing owns export until
`Duration` is edited; clearing exact timing also falls back to `Duration`.
Fractional or larger exact values receive a scoped omission report. GP8 emits
rasgueado patterns and independent slap/pop beat properties. Beat tap follows
the consumer-specific normalization and rest omission described below.

`BeatEffects.PickStroke` is the authority for an authored pick direction.
GP8 preserves up, down, and absent marks independently from `BeatEffects.Stroke`.
Direct edits control output, and `BeatStrokeDirectionNone` removes the pick mark.
Validation and export reject undefined directions without changing the score.

`BeatEffects.RasgueadoPattern` retains each of the eighteen named GPIF finger patterns.
`HasRasgueado` remains its legacy presence view. On an imported beat, editing
only one view controls export, including clearing. Incompatible edits to both
views favor the named pattern and report `gp8.normalize.rasgueado-authority`.
A true boolean without a named pattern uses the pinned binary consumer's
`Ii` default and reports `gp8.normalize.rasgueado-unspecified`.
GP4 and GP5 source flags do not identify a finger pattern; GP3 has no such flag.
Unknown GPIF patterns receive a diagnostic and never acquire a substitute gesture.
Invalid public pattern values are rejected. Export does not mutate either view.

`BeatEffects.Fade` preserves `None`, `FadeIn`, `FadeOut`, and `VolumeSwell`.
Binary GP3 through GP5 presence maps to `FadeIn`. Those formats cannot author
the other variants. For a programmatic score, a nonzero typed fade is
authoritative and a true legacy `BeatEffects.FadeIn` falls back to `FadeIn`.
For an imported beat, editing only one view makes that view authoritative,
including clearing it. If both views are edited incompatibly, the typed value
wins and GP8 export reports the conflict. Reconciliation does not mutate the
public model. Fade values are notation marks only; dynamics, hairpins,
mix-table volume, playback automation, and envelope timing are independent.

`BeatEffects.VibratoStrength` preserves the beat-wide whammy-bar vibrato as
`Slight` or `Wide`, independently from note vibrato. Binary GP3 through GP5
bar vibrato maps to `Wide`. GP3 finger vibrato sets the note strength to `Slight`.
For a programmatic score, a nonzero typed strength is
authoritative and a true legacy `BeatEffects.Vibrato` falls back to `Slight`.
For an imported beat, editing only one view makes that view authoritative,
including clearing it. If both views are edited incompatibly, the typed view
wins and GP8 export reports the conflict. Reconciliation does not mutate the
public model.

`BeatEffects.TremoloPicking` is the beat-wide authored authority, matching the
Guitar Pro and AlphaTab models. `TremoloPickingEffect.Duration` is the authored
subdivision: eighth, sixteenth, and thirty-second values map to GPIF `1/2`,
`1/4`, and `1/8`. These target values must be plain: a dot, double dot, or
non-default tuplet changes the authored duration and receives the scoped rate
omission instead of being flattened to its base value. Binary marks 1, 2, and
3 use the same order. The legacy
`NoteEffect.TremoloPicking` field remains a compatibility fallback when the
beat-wide pointer is nil; the final note-local value wins when legacy notes
conflict. Equality includes the complete authored duration, not only its note
value. A non-nil beat-wide value wins over all note-local values, and export
reports that conflict without mutating the score. Clear the beat-wide pointer
before editing through the legacy field.

Guitar Pro GPIF supports only the default notation style and marks 1 through 3.
AlphaTab's general model also admits marks 0, 4, and 5 plus the `BuzzRoll` style,
but its Guitar Pro writer does not serialize those extensions. GP8 export
therefore reports an unsupported subdivision separately from an unsupported
style. A supported rate is still emitted when only the style is omitted. GP3
has no tremolo-picking source record.

GPIF imports the AntiAccent value `normal` without case sensitivity, including
AlphaTab exports. GP8 writes the canonical `Normal` spelling.

GP8 preserves accents, ghost notes, staccato, palm mute, dead notes, let ring,
hammer origin, tapping flags, slide flags, harmonic kind, and trill fret.

`TrillEffect.Fret` is the target MIDI pitch (0–127). GP4 and GP5 store a
relative fret, so import adds the open string tuning. GPIF stores the pitch
directly. Note XProperty `688062467` stores half the trill cycle in ticks.
GP6 keeps its original target in the model. Guitar Pro imports the period
without an active trill, so GP8 export reports `gp8.omit.gp6-trill-target`.
Changing the target or period activates the edited trill.
An absent period defaults to 120 ticks. Import rejects malformed, nonpositive,
duplicate or unrepresentable periods. It selects a plain or dotted duration
when possible, otherwise an exact tuplet. Both 0:0 and 1:1 mean straight time.
GP8 preserves integral half-cycles and reports `gp8.normalize.trill-duration`
for fractional periods. Dotted and tuplet periods with whole ticks are exact.

`NoteEffect.Accent` is authoritative when it is nonzero and emits the exact
normal, heavy, or tenuto GPIF flag; tenuto uses `0x10`. When `Accent` is
`NoteAccentNone`, `AccentuatedNote` and `HeavyAccentuatedNote` are compatibility
fallbacks. A conflicting typed and legacy accent produces a normalization
report, and the typed value wins. `NoteEffect.VibratoStrength` is likewise
authoritative when nonzero and preserves `Slight` and `Wide` exactly. A true
legacy `Vibrato` value falls back to `Slight` when the typed strength is absent.
GP4 and GP5 bends take vibrato from the first bend point. Later point
flags remain available on the curve. The initial vibrato does not carry
over to subsequent bend segments. In GP5, when the tie destination begins
a hammer-on or pull-off without its own bend, the preceding bend's note-level
vibrato flag supplies slight vibrato to both tied notes. A GP5 bend and
release with note vibrato and zero pitch at both ends completes on the
marked beat. The tied beats hold the original pitch without vibrato.
GP4 and GP5 percussion keeps the raw
let-ring flag but omits it from GP8 with `gp8.omit.legacy-drum-let-ring`.
Beat-level vibrato uses the separate `BeatEffects.VibratoStrength` contract.

`BeatEffects.WahPedal` preserves a beat-local None, Open, or Closed event.
None means no event; it does not reset an earlier pedal event. GPIF writes
Open and Closed on the owning beat. GP5 maps 0..49 to Open and 51..100 to Closed.
The midpoint 50 has no corresponding pedal event. Value -1 means no event.
Values outside -1..100 remain in
`MixTableChange.Wah.Value` with `Binary.Beat.Wah.Unsupported`; GPIF export
reports `gp8.omit.wah-legacy-state`. GP3 and GP4 have no wah event byte.

Imported edits to either WahPedal or the legacy value control export.
Clearing the legacy pointer removes the event. Incompatible edits to both
favor WahPedal and report `gp8.normalize.wah-authority`. A nonzero programmatic
state takes precedence; otherwise the legacy value supplies the event.
GPIF import leaves the legacy mix-table pointer absent. Export never mutates
these views. Intermediate legacy values preserve the consumer state but report
`gp8.normalize.wah-legacy-value`. GPIF has no legacy wah display field:
`gp8.omit.wah-display` reports the exact boolean for a present event, unsupported
state, or nondefault flag. Static sound settings do not supply pedal events.

`BeatEffects.Tap`, `Slap`, and `Pop` preserve independent beat techniques.
GP3–5 imports map the legacy enum to one state. GPIF imports combine enabled
Slapped/Popped properties and derive Tap from actual note Tapped properties.
The legacy `SlapEffect` projection uses Pop, then Slap, then Tap priority.
On imported beats, edits only to the legacy enum replace all three states;
edits to the independent states control those states, including clearing.
Incompatible edits to both views favor the independent states and report
`gp8.normalize.beat-technique-authority`. Programmatic nonzero states take
precedence; otherwise the legacy enum supplies the states.

GPIF retains slap and pop as independent beat properties. Its pinned consumer
requires a note Tapped property for beat tap. When needed, export adds that
property to the first output note and reports `gp8.normalize.beat-tap-note-flag`.
Export does not change the authored note. Tap on a rest reports
`gp8.omit.beat-tap`; export does not add a note. Authored note Tapped flags remain
independent and retained. If these flags conflict with a cleared beat Tap,
`gp8.normalize.beat-tap-note-authority` reports the consumer's enabled beat Tap.
LeftHandTapped remains independent in every combination.

`NoteEffect.Hammer`, `Tapped`, and `LeftHandTapped` retain the GPIF
`HopoOrigin`, `Tapped`, and `LeftHandTapped` properties independently, including
when more than one is set. GP8 export writes each property independently. `NoteEffect.HammerDestination` retains the independent authored destination
marker. The consumer derives links separately, as described below.

`NoteEffect.LeftHandFinger` and `RightHandFinger` preserve the independently
authored note fingerings. Use `HasLeftHandFinger` or `HasRightHandFinger` to
distinguish an authored `Thumb` or `Open` value from absence. Nonzero named
fingers remain compatible without these markers. GPIF preserves Thumb, Index,
Middle, Annular, and Little as `P`, `I`, `M`, `A`, and `C`. It has no note-level
spelling for Open, so GP8 export reports only an explicitly authored Open value
as omitted. Export computes this presence rule without modifying the score.

Validation rejects unknown fingering, accent, vibrato-strength, and slide enum
values. Parse diagnostics reject a missing technique payload and classify
unknown slide bits.

GP8 preserves bend and whammy curves when the target can keep their shape.
Guitar Pro ignores GP3's scalar tremolo-bar depth. The model keeps the
decoded points and GP8 reports `gp8.omit.gp3-tremolo-bar`. Edits to the
points activate the curve.
The writer can remove a collinear point without changing the curve. It reports
unequal middle values, point vibrato, and summary fields. Strict export rejects
each unapproved change. Parse diagnostics check GPIF curve numbers before they
enter narrow legacy fields.

For repeated GP3–5 bends that exceed the available controls, GP8 export
uses the first and last occurrence of the peak when reached on the initial
rise, and the first arrival at the final pitch. A later, higher rise can
retain its endpoints. The writer reports
this simplification as `gp8.normalize.bend-curve`.

GPIF consumers interpret some monotonic whammy controls as one standard
gesture. Export reports normalization when that interpretation removes an
interior hold or changes a noncollinear intermediate rate. The report is based
on the interpreted target curve, not only the emitted XML coordinates.

Standard bends use three or four wire control points to identify one gesture.
A delayed ramp starts at the end of its initial hold. A final
hold uses its early destination for redundant middle controls; it does not
create a nonmonotonic tuple from the terminal hold endpoint.
Import converts these controls to the canonical public gesture. It does not
change a custom curve or remove a point that has vibrato. A missing GPIF bend
destination offset means the end of the note. A middle value without middle
offsets means the midpoint. GP8 export reports an authored initial or final
hold when this standard gesture encoding cannot keep the hold boundary.

Four-point note bends and whammy curves also represent named GPIF roles: origin, middle1,
middle2, and destination. A bounded tuple can place the destination before
middle2 when both middle values match, origin precedes both middles, and the
destination does not precede origin. Import and export retain all four roles
and exact offsets without sorting. Other unordered curves remain invalid.
Finite offset bounds, point vibrato, and unsupported shapes retain their
existing checks and loss reports. Whammy consumer interpretation still reports
a removed hold or changed rate. Distinct middle offsets such as 35 and 35.5
remain distinct despite sharing one legacy Position. GP6 named properties and
the GP7/GP8 Whammy element use this same percentage authority.

The GP7 and GP8 canon sources author note177 at offsets 0, 50, 50, 35.
Go preserves those controls. Pinned AlphaTab keeps only the hold endpoints
at offsets 0 and 21 on its 0-through-60 scale, for both source and output.
Both complete sources now export. Track2 sound event1 has bar179 and a
GPIF Sound position of 2 quarter notes. That 6/4 bar gives a public
`SoundAutomation.Position` of 1/3. The bend regression retains this event.

GP8 percussion resources cover every resolved staff, including articulations
used only by grace notes. The writer emits staff definitions before the shared
instrument set because the pinned consumer applies that set only to staves that
already exist. GPIF stores one percussion notation line count per track. Equal
staff values are preserved; a later conflicting value is reported and strict
export refuses it unless that exact normalization is allowed.
GP8 preserves named percussion notation patches by element and articulation
name. The current staff line count and articulation positions control the
patch on export. Patches contain no MIDI definitions. A nonstandard line count
without a source patch receives a custom patch so Guitar Pro keeps the staff
instead of applying its five-line drum kit default.

GP4 converts artificial harmonic codes 15, 17 and 22 to the octave.
GP5 taps use the distance from the stopped note to the tap. A distance
outside the supported nodes selects an artificial octave. GP4 natural,
pinch and semi flags and legacy artificial positions beyond fret 24 remain
in the model. GP8 plays those notes as ordinary stopped notes and reports
`gp8.omit.legacy-harmonic`. Editing the kind, touch point or stopped fret
makes the edited value authoritative.

`HarmonicEffect.FretFloat` is authoritative when both harmonic fret fields are
present. GP8 reports a conflicting legacy `Fret` value as a normalization. It
also reports harmonic pitch spelling and octave because the target does not
emit them. Import rejects malformed, non-finite, and out-of-range harmonic
frets. GPIF harmonic type names are case-insensitive on import and use Guitar Pro’s canonical spelling on export. A GPIF feedback harmonic remains distinct through import and GP8 export.

GP8 preserves a chord name, string pattern, representable first fret, barre
ranges, and finger assignments. `Chord.Strings` is the diagram width and order
authority from highest string to lowest string. `Chord.Fingerings`, when
non-nil, parallels that slice; `FingeringUnknown` means no authored assignment,
while `FingeringOpen` preserves a GPIF `None` position whose string state
distinguishes muted from open. `Barre.Start` and `Barre.End` are one-based
positions in `Chord.Strings`. Direct public edits are authoritative and export
does not modify them. For an unchanged GP3 chord without finger assignments,
Guitar Pro displays fret dots. The model retains the original barre ranges.
Export reports `gp8.omit.gp3-chord-barres` and leaves out the finger group
that would draw bars across those dots. Set `ShowFingering` to true, supply
fingerings or edit the barre ranges to request explicit positions.
For other chords without fingerings, GP8 export assigns a distinct
finger to each representable barre only for the target encoding. Conflicting
range endpoints, repeated finger/fret groups, invalid indices, and unchecked
numeric mappings are rejected. GPIF `Ring` and legacy `Rank` both import as
`FingeringAnnular`; export emits `Ring`. GP4 and GP5 seven-slot storage is
trimmed to the actual chord string count. Interval omissions and legacy chord
descriptions remain separately reported losses. Imported chord occurrences own
separate mutable slices and pointers. Staff-local definitions take precedence
over track definitions with the same identifier.

`Chord.ShowName`, `ShowDiagram`, and `ShowFingering` are independent display requests.
Each imported chord occurrence owns its pointers. Direct edits control GP8 output.
Nil pointers retain the existing target default true. A GPIF Diagram defaults all three flags to true.
Without a Diagram, the name defaults to true and diagram/fingering display defaults to false.
Explicit true and false properties override each default independently. Invalid property spellings produce a scoped invalid-data diagnostic.
The legacy binary `Chord.Show` field remains a separate reported omission.
The editable GPIF `DiagramWorkingSet` is independent of diagrams referenced
on beats. The staff palette takes precedence over the GP6 track palette.
The writer retains duplicate and unused entries. Editing beat diagrams
leaves the imported palette intact. For unedited GP5 shapes with hidden,
inactive finger assignments, the exporter estimates simple non-barre
fingerings in ascending fret order. Authored edits take precedence.
Display flags do not discard string or finger data. The existing GP8 writer supplies a muted fallback diagram for an empty string slice.
The independent display receipt records that fallback separately from the retained flags.

GP8 emits the canonical `Ring` token for an annular chord finger. Pinned
AlphaTab recognizes the legacy `Rank` spelling but ignores `Ring`. Export
reports each lost annular barre with `gp8.omit.chord-annular-consumer-barre`.
The report applies to explicit fingerings and synthesized third barres.
The writer retains the finger meaning and exact GPIF positions. Strict
preservation refuses the consumer loss unless the caller allows its code.

Grace notes keep their order, exact fret, articulation identity, dead state,
placement, transition, and supported duration. GP8 reports a raw source fret,
an unsupported duration, a conflicting legacy fret, a noncanonical velocity,
or a bend transition. Reused grace definitions produce independent occurrence
data. When a duration has dots or a nontrivial tuplet, exceeds 255, or a
group exceeds 256 sequence slots, import keeps the source grace beats
intact to avoid narrowing the duration or wrapping the sequence number.
GPIF grace beats with pick strokes, brush or arpeggio directions, chords,
free text or lyrics also stay intact. Their marks remain on the grace beat
and the regular beat starts at the same time.
GPIF associates a percussion grace group with the following beat rather
than a particular note. Import first uses an exact percussion-note match, then
assigns unmatched grace notes across the following beat's notes in stable order.

Guitar Pro uses a thirty-second note for imported GP3–5 graces, both before
and on the beat. The source denominator remains in `GraceEffect.Duration`.
GP8 reports `gp8.normalize.grace-duration` when it changes the duration.
Editing the denominator overrides the imported default.

The GP4 fade-to-black grace record at byte70913 is `16 06 02 02`.
Public Parse retains transition Bend at track6/measure201/voice0/beat4/note0/grace0,
with fret22, raw fret22, duration32, velocity95, and before-beat placement.
Pinned AlphaTab ignores this transition byte. Its raw grace beat4 precedes
owner beat5 on string6 and has no bend, slide, or hammer effect.
Its finalized grace duration8 does not replace the authored duration32.

GP8 reports `gp8.omit.grace-bend-transition` at the owning note. Strict export
refuses output unless that exact omission is allowed. Allowed output keeps
the grace placement and owning string; it does not fabricate a bend curve.
Matching absence in the pinned consumer proves this omission policy only.
Future preservation requires independently verified curve semantics, not a
curve inferred from adjacent frets.

GP6 Element/Variation pairs resolve all 17 kit elements and three variations
to builtin input identities, then independent track-local notation/playback
definitions. Missing or out-of-range pairs are errors. An explicit GP7/8
InstrumentArticulation remains authoritative when both encodings occur.
Builtin identities never alias an existing custom table index.
Guitar Pro 8.1.5 native conversion is the mapping authority: GP6 kick uses
input 36 on staff line 7; ride bell uses input 53. Unused in-range variants
resolve to kick 36, matching native conversion. AlphaTab 1.9.0 differs for
these pairs, so consumer verification uses the exported explicit definitions.
`testdata/gp8/gp6-percussion-elements.gp` records native conversion of the
51 synthetic GP6 element/variation cases, including noteheads and playback.
These source-import differences are pinned-reference defects tracked under
[the reference-difference backlog](https://github.com/CaliLuke/go-guitar-pro/issues/40),
not limits of the exported explicit GP8 definitions.

Percussion articulations retain separate notation and playback identities even
when two definitions use the same output MIDI value. GP8 also creates builtin
fallback definitions for identity-free main and grace notes. Import and public
validation reject invalid articulation identities and MIDI ranges. Notehead
options change only the requested output notation. The built-in kit covers 94 distinct
inputs. For inputs 0–28, 32, 88–90 and 121, Guitar Pro 8.1.5 retains matching
`Fret` and `Midi` values with `InstrumentArticulation` set to `-1`. These
notes have no assigned sound. A track definition for that input takes
precedence. If the kit would be empty, GP8 requires an element, so the writer
emits an empty `unknown` element without an articulation. A requested notehead
override on an unassigned input produces an omission report.

For GP3–5 songs, the fallback kit preserves source input 40 while assigning
Guitar Pro’s standard snare (output 38). Shaker inputs 82 and 122 use output
54. Explicit track definitions take precedence over legacy playback defaults.
New GP8 scores retain the electric snare and native shaker definitions.
Drum tabs use one-based GPIF slot order in `Note.String`. The GP3–5 reader
reverses the binary slot order before resolving ties. GP8 writes the resulting
slot minus one and the paired C-1 pitch placeholders used by Guitar Pro.

An explicit percussion grace `ExactFret` is its input identity, including
values outside the native table. A binary percussion grace keeps its own
input, including unassigned zero. Its tab slot follows the kit and string
count. GPIF graces retain their own authored slot independently of the owner.
A programmatic zero with neither `ExactFret` nor `RawFret` inherits the parent input.

GP8 keeps the authored order of tempo and sound automations. It does not sort
same-bar events by position. Parse diagnostics report missing values, broken
sound references, unknown automation types, and unsupported channel-strip
types. Tempo and sound events retain their interpolation in `Linear`.

Score lyrics and track lyrics have separate public scopes. Binary score lyrics expose
`Lyrics.TrackIndex` and `LyricLine.StartMeasureIndex` as zero-based references;
`-1` means that the source stored its unassigned zero value. Line order is the
slice order. GP8 projects assigned score lyrics onto the selected track when
its explicit `Track.Lyrics` list is empty. Equivalent lists produce one copy.
If the lists conflict, explicit track lyrics win and `gp8.omit.score-lyrics`
reports the omitted score representation. Unassigned score lyrics keep that loss.
Invalid track references are rejected. Export does not modify either list.
Clear explicit track lyrics to restore the score fallback; clear both to remove it.
GP8 import exposes projected lines as `Track.Lyrics`, including empty text and exact offsets.

Beat lyrics and `Beat.Text` remain separate from these ordered track lines.
Pinned AlphaTab suppresses every track lyric dispatch when any beat lyric element exists.
Export reports `gp8.omit.track-lyrics-consumer-dispatch` for each affected track.
Both scopes remain intact in GPIF and Go. Without beat lyrics, the consumer
assigns track syllables to first-staff beats, starting at each line's measure offset.
It skips rests and empty beats, interprets lyric punctuation, and drops unplaced syllables.
It does not expose the raw line table after dispatch. Empty lines retain wire
shape but contribute no syllables. The dispatch flag is absent from the
public lines, so false still produces a public projection diagnostic.
Unchanged lines retain false on export. Changing the text or offset requests
dispatch. Unused binary tracks receive an empty dispatched lane.

Metadata and track lyric text use the shared GPIF text encoder. CDATA preserves
line breaks, tabs, Unicode, XML characters, and boundary whitespace.
Text containing a CDATA terminator or carriage return uses decimal character references.
The writer protects boundary spaces in escaped text with decimal references.
Go and AlphaTab 1.9.0 retain that text under strict preservation.

Notices join with literal line separators. Leading and trailing empty entries remain
representable, but an embedded newline loses the original slice boundary.
That case retains `gp8.normalize.notice-lines`. One empty notice retains
`gp8.omit.empty-notice`. Independent writer, comments, date and clipboard omissions
do not replace any supported credit.

An enabled local backing track must refer to an archive entry with audio data.
Its frame padding must fit in a signed 64-bit frame count. Sync points preserve
their authored bar, position, tempo, visibility, frame, and media-time values.
GP8 export embeds enabled `Local` backing tracks, using the public record as the
edit authority for asset metadata, path, bytes, and padding. The GP8 target uses
a signed 32-bit frame-padding field, so export rejects values outside that range.
Asset paths that collide with fixed GP8 archive members are also rejected.
Disabled and non-local backing-track records remain explicit omissions.

GP8 emits `Song.SyncPoints` in authored order. `AudioFrame` and `BarPosition`
are authoritative; conflicting `FrameOffset` and `Position` compatibility views
receive their existing normalization reports. Set both views when editing them
together. `MediaTimeMS` must match `(AudioFrame - FramePadding) / 44100 * 1000`;
validation rejects a stale projection. Export does not mutate these fields.

Frame offsets remain exact decimal integers in GPIF. Pinned AlphaTab converts
them to binary64 media time. Nonrepresentable integers receive
`gp8.normalize.sync-point-consumer-integer`. Exact bar positions that cannot
survive the numeric GPIF representation receive
`gp8.reject.sync-point-position-precision`. Neither path silently narrows authored
values. Occurrence, position, interpolation, and visibility survive independent
consumption for representable values.

GPIF and Go retain `ModifiedTempo` and `OriginalTempo`, including nonzero values.
Strict GP8 export accepts these fields without an allowance or a loss report.
Pinned AlphaTab ignores both fields. This reference limitation remains covered
by the independent consumer test and does not restrict library serialization.
The exporter no longer emits `gp8.omit.sync-point-consumer-tempo`.
Existing allowlists can retain that code without changing export behavior.

If an omitted backing track has nonzero padding, each point receives
`gp8.normalize.sync-point-consumer-padding`: its frame survives, but target media
time changes. Strict export requires each applicable allowance. Export remains
partial for these documented consumer limits.

The GPIF source audit accounts for every known wire field and named dispatch.
It rejects conflicting duplicate properties. It also keeps an explicit source
state when zero and absence have different meanings. New wire fields or
dispatch cases fail the inventory until the ledger classifies them.

Validation, preflight, and export use the same format-independent invariants.
These read-only operations do not change the score. A failed strict file export
does not replace an existing file and does not leave a new partial file.

The whole-corpus receipt covers every inventoried fixture in one pinned
AlphaTab batch. It stores counted diagnostic signatures and exact semantic
differences. Each difference records its path, both values, a narrow reason,
and an open issue. A snapshot update does not accept a new difference. A new
or changed difference has no classification, and the strict test fails.
Each counted diagnostic also hashes every source and object location. This hash
detects location drift without storing every repeated diagnostic in full.

Test sufficiency uses several independent signals. The contract inventory
checks breadth. The AlphaTab oracle checks results through another importer.
Metamorphic tests check equivalent structures. Deterministic mutation tests
check that realistic faults make tests fail. Structural fuzz tests check
malformed input and valid nested score graphs. Statement coverage remains a
minimum execution measure. No one signal proves that the code has no defects.
Together, these signals make missing evidence visible and measurable.

Each public field has a disposition-bearing runtime assertion. The semantic
matrix compares that declaration with the complete public-field partition. A
new field cannot inherit a broad feature claim. The mutation gate swaps two
unrelated dispositions and requires the matrix to fail. Another mutation
removes represented-field serialization and requires its case to fail. These
checks do not replace stage-specific and value-specific behavior evidence.

This policy supports gradual migration. New code can use `Score`, exact value
types, staves, diagnostics, and preflight reports. Existing `Song` code remains
source compatible.

Timed `BeatStatusEmpty` occurrences export as rests, with
`gp8.normalize.empty-beat` at the authored beat. Their rhythm and text remain
unchanged. An absent voice has no authored beat and produces no such report.
GP8 records four voice slots with `-1` for absence. Go preserves interior absent
slots and trims trailing absent slots. Pinned AlphaTab creates an empty quarter-note
placeholder for an interior gap and drops trailing absent voices. GP5 uses a single
empty beat with no strings as a second-voice placeholder. Its rhythm can
include dots or a tuplet. Guitar Pro displays a rest when that rhythm fills
the measure. An unused 15ma flag alone does not activate the voice.
Decorated and multi-beat voices still undergo normal decoding.

Harmonic kind and fractional fret are independent of legacy harmonic spelling.
All six kinds retain fret `2.4` in GPIF, Go, and the pinned consumer.
Authored harmonic pitch or octave produces one `gp8.omit.harmonic-pitch` report.
A conflicting legacy fret produces a separate authority report. Strict export
requires each applicable code; allowing spelling loss does not allow fret conflict.

`Note.Ornament` is the authority for each note’s turn or mordent.
GPIF stores Turn, InvertedTurn, UpperMordent, or LowerMordent; an absent element means None.
Each parsed occurrence owns its value, including occurrences that share a source definition.
Direct edits preserve string, fret, and adjacent notes. Unknown source strings produce an unsupported-feature diagnostic.
Export rejects undefined enum values before writing the score.

`Beat.Timer` owns one beat's timer mark. Nil means no timer.
A present `BeatTimer` with nil `Milliseconds` requests a derived playback timer.
A non-nil millisecond value is explicit, including zero. Direct edits control export.
Each parsed beat occurrence owns independent timer pointers, even when definitions are reused.
Finalization does not calculate playback time. GP8 emits -1 for a derived request.
The pinned importer retains that request as `showTimer=true` and `timer=null`.
MIDI generation can later replace a consumer timer with its calculated playback time.

Explicit milliseconds must be integers from zero through 9007199254740991.
This safe-integer boundary is the library's exact consumer contract, not a universal GPIF limit.
Empty and -1 source values request derivation. Other negative or malformed values produce `GPIF.Beat.Timer.InvalidValue`.
Permissive import retains a derived request for invalid text; strict import rejects it.
Invalid authored millisecond values produce `score.beat.timer` and hard export rejection.

`GraceEffect.Timer` owns the timer request on an attached grace beat.
It uses the same absence, derived, explicit-value, and numeric-boundary rules as `Beat.Timer`.
Each parsed grace occurrence owns independent timer storage, including notes in one source grace chord.
A direct edit controls the timer on the generated grace beat. Clearing all chord members removes that mark.
Finalization does not calculate or replace timers.

Notes in one grace group must request equal timer states by value.
The group uses the existing sequence, duration, velocity, and on-beat placement.
Unequal requests produce `score.grace.timer-conflict` at the conflicting owner note, with the grace index in the reason.
Invalid grace milliseconds produce `score.grace.timer` at the owner note and cannot pass through an export allowance.
Groups in separate beats, voices, or staves remain independent.

If a timed pending group contains an unmatched note or more than 256 beats, the importer retains the complete ordered group as standalone grace beats.
This representation preserves each source chord and its single timer without splitting or reordering notes.
These beats retain their timer in `Beat.Timer` and have zero ordinary duration during finalization.
Groups without timers keep the existing attachment behavior.

`Note.AccidentalMode` owns an authored accidental choice independently of numeric
pitch. Its zero value, `NoteAccidentalDefault`, requests automatic spelling.
GP8 resolves it against the measure key and emits both `ConcertPitch` and
`TransposedPitch`. Guitar Pro requires both records to retain pitched notes.
GP8 checks each step against its own key and omits the accidental on
an in-key natural to preserve automatic notation. Altered steps and cancellations
use explicit accidentals so the pitch records agree with numeric pitch.
Set the mode to Default after a pitch-context edit to request automatic respelling.
The other modes request natural, sharp, double sharp, flat, or double flat.
An explicit natural emits an empty `Accidental` child. Concert pitch includes
tuning, fret and capo. Written pitch also accounts for display and octave context.
Native Guitar Pro can rewrite written octave coordinates while retaining the
notation marks and exact sounding pitch.

GPIF octave zero starts at MIDI zero. Contradictory modes and undefined
enum values fail validation without changing pitch or mutating the song.

On GPIF import, `TransposedPitch` wins over `ConcertPitch` regardless of property
order. An absent accidental child means default. An empty child means natural.
A distinct concert accidental produces `GPIF.Note.Pitch.Authority`. This reports
the concert spelling that the public mode cannot edit independently.

Numeric fret, tuning, capo, display transposition,
beat octave, and clef octave remain the pitch context. The `AccidentalMode` field
controls spelling. A default value restores automatic spelling.

After a numeric pitch edit, update or clear an incompatible accidental mode.

Neither edit rewrites the other authority. Invalid source step, token, or octave
produces `GPIF.Note.Pitch.Invalid`. Numeric source checks account for the original
notation coordinate system described below.

The legacy `Note.SwapAccidentals` field remains a separate contextual preference.
It does not overwrite `AccidentalMode` after parsing or editing. GP8 still reports
`gp8.omit.swap-accidentals`. The writer has no faithful target mapping.
The API does not expose the consumer's forced-hidden accidental mode because
these GPIF pitch properties cannot encode it distinctly.

Absolute notes use `Note.Value` for both numeric pitch and spelling. GP6
octave and tone map to `12 * octave + tone`, with a missing tone defaulting
to zero. GP8 writes octave, tone, fret, MIDI and both native pitch records
from the same note value.

GP8 reports `gp8.omit.note-accidental-context` for an authored mode on percussion,
staves with omitted sounding transposition, and natural harmonics without a
matching fret. Strict export rejects this omission unless the export policy
explicitly allows it. A natural harmonic uses the spelling of the fretted
pitch when its exact touch position matches the fret or the legacy fractional
node. Harmonic pitch and octave metadata retain their own omission reports.

A GP6 standard-only part without a tuning keeps absolute MIDI values in
the model. GP8 also needs string positions to distinguish notes in a tied
chord. Export retains the tied strings and assigns the other notes in
descending pitch order. A grace has its own position. The exact hidden
fingering of a chord can vary. Reimport uses the absolute value only when
the standard-only part's octave, tone, MIDI and derived position agree.
Changing the pitch or tuning invalidates a position that no longer matches.

GPIF import reports `GPIF.Note.Pitch.Context` when context prevents supported
spelling interpretation. A negative derived fret in numbered notation imports as
an absolute pitch with `String=0`. The MIDI value and spelling survive edits
without adding an open-string pitch. An attached grace
uses `GraceEffect.AccidentalMode` and its own fret. It inherits the string,
staff and clef. The regular beat's octave shift and spelling stay independent.

An unchanged imported note can retain a GPIF spelling in a different notation
coordinate system. For example, `serenade.gp` uses nominal-tuning transposed
spelling, and `ottavia.gp` excludes octave marks from that source pitch. The
numeric concert record establishes sounding pitch. An immutable private receipt
retains the selected source pitch and its concert context where required.
This receipt adds no second public pitch authority.

GP8 emits these original pitch records while the mode, fret, string, tuning,
capo, transpositions, and octave marks remain unchanged. A change to any of
those values invalidates the receipt. Export then derives spelling from the
edited numeric context and validates the requested accidental. Clearing the
mode removes the preference. Reimport retains the original context across
successive exports. Derived spellings must use GPIF octaves -1 through 11.
Validation rejects an out-of-range written octave before serialization.
Malformed pitch syntax, contradictory concert pitch, and
unsubstantiated transposed-only pitch contradictions remain invalid source data.

`Song.SystemLayout` and `Track.SystemLayout` retain independent authored system counts.
A non-nil track layout controls that track. Export copies score counts to an unspecified track and reports `gp8.normalize.track-layout-inheritance`.
The pinned consumer uses track counts for one displayed track and score counts for multiple displayed tracks. It does not inherit missing track counts.
Export never overwrites the authored arrays. Reimport exposes inherited counts as explicit track values.
For unedited GP6 arrays, export fills the open final system to the default
where possible and adds rows until all bars are assigned. It trims the last
row at the score boundary and reports `gp8.normalize.gp6-systems` when counts
change. The parsed array retains any signed terminal remainder. An edit to
the default or the array takes precedence for that scope.
GP3–5 desktop imports start with four bars as the score default and three
as each part's default. The opening part has its own system counts. On a
single staff without an authored layout, short GP3 and GP4
chord charts fit up to eight bars on a system. The legacy estimate fits six
to eight bars of rests according to meter, key changes and repeat barlines.
Short monophonic GP5 parts fit four to six bars with up to 24 beat slots.
For longer GP5 parts in standard notation, export packs bars using the
square root of each printed duration, including implicit rests. It reserves
space for the opening meter, system-start bar numbers, key signatures,
accidentals in the written octave, techniques and visible tablature. The
estimate is recalculated on each export. It never sets the parsed layout.
Parts with annotations or grace groups use the legacy column estimate.
Explicit layouts and authored bar scales take precedence.
Within a layout, a zero default count means the source element is absent. A nil array is absent; an empty array remains explicit.
If both fields are empty, export emits an empty array to retain the explicit scope and reports `gp8.normalize.empty-layout-array`.
Reimport then exposes an empty array instead of nil. An explicit empty track scope continues to override score counts.
Positive counts must fit a signed 32-bit integer. The consumer default for an absent count is three.
`MeasureHeader.DisplayScale` and `Measure.DisplayScale` retain independent positive finite scales. Nil means absent and resolves to one.
The separate native bar float 1124139521 survives scale edits independently.
GPIF uses master XProperty 1124073984 and bar XProperty 1124139520. Both export as Double; bar import also accepts Float, with Double taking precedence.
GPIF first-page and running header and footer HTML blocks survive independently
of the style templates. An explicit empty block suppresses the application
default, whereas an absent block leaves the choice to Guitar Pro.
GPIF beaming groups keep their original trailing zero slots on export while
public groups contain only positive values. GP5 grouping uses four slots.
Explicit zero beam mode and flip records survive until an edit overrides them.
A count on a repeat opener is separate from the public repeat end. Adding an
end replaces the stored opening count.
Each parsed bar occurrence owns its scale. Legacy line-break and display-width policies remain separate.

Six original GP6 fixtures contain the unreachable final remainder [4, -3] for a one-bar score.
A negative final entry is retained only when the sum of all counts equals the score length and the preceding counts exceed it.
All reachable system counts remain positive. Other zero or negative counts are rejected.

`Song.Style` owns the optional global `ExtendedBarLines` and `BarNumbers`
settings from GP6 through GP8 BinaryStylesheet records. Their values apply to the
whole score, independently of measure barline fields. Direct public edits control
export. A nil leaf removes that key and lets the consumer use its default:
false for extended barlines and AllBars for numbering. A nil `Song.Style` exports
an empty stylesheet; reimport creates a style container. PartConfiguration may
then populate independent view preferences.

GP7 and GP8 archives can also carry native engraving in
`Content/Stylesheets/score.gpss` and individual `scoreview<ID>.gpss` members.
The reader bounds the referenced layers to one MiB combined. The first view
belongs to the full score. Each subsequent view follows its track. IDs must
be distinct nonnegative signed 32-bit integers. Incomplete view lists and
duplicated tracks leave view generation to Guitar Pro. The score layer survives.
For sources before revision 13007, Guitar Pro supplies field 43.1 with value
3 when field 43 contains only the size. Export makes that default explicit.
A change to the effective binary style drops the opaque layers so they cannot
override an edit. The separately recognized legacy preset supports targeted
updates. A single-part notation flag that differs from the score survives
until an edit changes the effective staff notation.

The checked binary codec retains other validated records, including their keys,
types, payload bytes and order. This transport does not establish public semantic
support for those settings. Editing either owned field preserves all other
records. Setting `Song.Style` to nil discards the imported stylesheet. Duplicate
owned keys use the last source value and export as one record. The codec checks
all eight value types, UTF-8 strings, lengths, boolean bytes and supported policy
values. It rejects a stylesheet larger than one MiB. Authored undefined numbering
policies are validation errors and cannot be allowed as export losses.

`ScoreStyle.MultiRest` applies to the multi-track view. `Track.MultiRest` applies
when that track is viewed alone. PartConfiguration stores these preferences in
separate ordered score views. Direct edits control their corresponding view.
There is no inheritance between the global and single-track settings. Parsed
values use independent pointers. Missing views leave the corresponding field nil.
Nil requests default to false on export; the generated views contain explicit
false bytes. The pinned consumer retains the global boolean and a set of enabled
single-track indices. It leaves that set null when no track is enabled. This
absence/default normalization does not discard an authored true or false value.
Changing these requests does not remove measures or change their order.
`NoteEffect.Hammer` owns the authored hammer/pull origin marker.
`NoteEffect.HammerDestination` owns the separate GPIF destination marker.
Each boolean controls its own GP8 property. Changing or clearing one does not
change the other. Finalization preserves both values and does not invent an
endpoint or a chain. GP3 through GP5 provide the legacy origin flag. On import a change of
fret on the same string in the following beat establishes the destination.

A GPIF `HopoDestination` with an `Enable` child sets the destination marker.
The child text does not control presence. A missing child produces an invalid
data diagnostic. Broken note references retain their existing diagnostics.
Repeated source definitions produce independent note occurrences.

The pinned consumer ignores the authored destination property. It derives links
from an origin to a later note on the same string. It also searches nearby
strings for left-hand tapping. An intervening ordinary note blocks that search
direction. In public Go coordinates, the search prefers the same string, then
higher string numbers, then lower string numbers. These derived links do not overwrite the public markers.

On fresh GPIF import, the consumer searches the remaining beats in the current
voice and the first beat of the next bar. Later beat links do not yet exist
during note finalization. The source method's nominal three-bar bound does not
extend this effective search range. Generated grace beats participate in the
same search, so a grace transition can supply an incoming link.

GP8 retains each authored property in the wire. If the consumer clears an
unlinked origin, export reports `gp8.omit.hammer-origin-consumer`. If no derived
incoming link retains a destination, export reports
`gp8.omit.hammer-destination-consumer`. Strict preservation requires a separate
allowance for each applicable code. An origin can create a consumer link without
an authored destination marker. This derived state does not add a public marker.

A grace group with an independent bend, destination marker, or other note
technique unavailable on `GraceEffect` stays in the voice as grace beats.
The source notes keep their marks without advancing the regular beat.

`ScoreStyle.HeaderFooter` owns optional template and visibility fields for Title,
Subtitle, Artist, Album, Words, Music, WordsAndMusic, Tabber and two Copyright
entries. Nil leaves omit their record and use the consumer default. An empty
string is an explicit empty template. An element with both leaves nil becomes
absent after export. Templates remain literal, including whitespace, Unicode,
CR and LF. Valid UTF-8 templates can contain at most 32767 bytes.

GP5 imports its two copyright strings into separate entries before joining them
for `PageSetup.Copyright`. GP5 templates and visibility stay editable in
BinaryStylesheet. The GP8 renderer uses the native GP5 import defaults for
unchanged fields and applies individual edits to the corresponding fields.
GP6 through GP8 import the supported BinaryStylesheet
records and populate the legacy PageSetup view. The legacy copyright visibility
bit reflects the first footer entry; the second entry retains its independent
visibility in HeaderFooter. Geometry and page-number values have no retaining
consumer mapping and still produce `gp8.omit.page-setup`.

After parsing, each changed PageSetup template overrides only its matching rich
template. A changed visibility bit overrides only the matching visibility field;
the copyright bit applies to both footer entries. Unchanged compatibility fields
leave rich edits, including absence, authoritative. For a new programmatic score,
a non-nil HeaderFooter container owns these values; PageSetup supplies legacy
values when that container is absent. Reconciliation never mutates either view.

An edited legacy copyright string splits at its first LF. Remaining text stays
in the second footer. Multiple separators produce
`gp8.normalize.page-copyright-lines`, which strict export rejects unless allowed.
An unchanged parsed GP5 source retains the original two string boundaries even
when either string contains LF.

No alignment API is introduced. Imported GP8 alignment records retain their exact
bytes and final consumer values, including non-default alignments. Projected
legacy templates omit alignment overrides and use the pinned defaults: centered
Title, Subtitle, Artist, Album and Copyright; left Words; right Music,
WordsAndMusic and Tabber. Clearing template and visibility leaves an imported
alignment record intact, so the consumer can still create its default element.

ScoreStyle also owns fourteen optional BinaryStylesheet display keys. `Brackets`
selects none, groups staves, or groups similar instruments. `SystemSeparators`
is independent. `HideDynamics`, `DisplayTuning`, `ChordDiagramsOnTop` and
`ChordDiagramsInScore` control global display requests; they do not change notes,
tuning pitches, chord definitions or legacy per-track display fields.
Unedited GP5 tracks use Guitar Pro's display defaults even when their
binary flags differ. Unanimous edits set the corresponding score preference.
Only pitched tracks vote on tuning display when present. Explicit score
and chord settings take precedence. The legacy renderer retains unrelated
engraving settings when dynamics, tuning, diagram placement or first-system
name orientation changes.

The single-track and multi-track name visibility fields remain independent from
their name-system modes. False visibility takes precedence over the mode in the
pinned consumer, regardless of record order. True visibility leaves the mode
active. Duplicate source keys use their last value. The first-system and
other-system short/full and horizontal/vertical requests are independent.
Direct public edits own each matching record; nil removes that record.

Absent records use these pinned defaults: grouped staves; no system separators;
visible dynamics; tuning and chord diagrams on top enabled; in-score chord
diagrams disabled; names on the first system, short and vertical. The Go model
keeps absent fields nil and does not replace them with these consumer defaults.

Name modes retain exact authored wire values 0 (first system), 1 (first system
of each page) and 2 (all systems). The pinned consumer has no separate policy for
mode 1. When names are visible, it resolves mode 1 to FirstSystem. Hidden names
remain Hidden. Export reports `gp8.normalize.track-name-page-policy` for each
mode-1 request, including a currently hidden view. Strict export requires an
explicit allowance; the wire and Go reimport still preserve value 1. This limit
is recorded in the stylesheet capability's partial export rating. Undefined
public enum values and malformed known record types are errors.

Empty-staff hiding and single-staff bracket overrides have no pinned GP mapping
and remain outside this contract. Header/footer fields, barlines and multi-rest
preferences keep their existing authorities and other validated records remain
unchanged.
