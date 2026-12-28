// SPDX-License-Identifier: MIT

package goguitarpro

import (
	"fmt"
	"math"
	"slices"
)

var sharpNotes = [12]string{"C", "C#", "D", "D#", "E", "F", "F#", "G", "G#", "A", "A#", "B"}

// PitchClass represents a pitch class.
type PitchClass struct {
	Note       string
	Just       int8
	Accidental int8
	Value      int8
	Sharp      bool
}

func pitchClassFrom(just int8, accidental *int8, sharp *bool) PitchClass {
	p := PitchClass{Just: just, Sharp: true}
	var pitch, acc int8

	if accidental != nil {
		pitch = just
		acc = *accidental
	} else {
		value := just % 12
		if value < 0 {
			value += 12
		}
		p.Note = sharpNotes[value]
		if len(p.Note) > 1 && p.Note[len(p.Note)-1] == 'b' {
			acc = -1
			p.Sharp = false
		} else if len(p.Note) > 1 && p.Note[len(p.Note)-1] == '#' {
			acc = 1
		}
		pitch = value - acc
	}
	p.Just = pitch % 12
	p.Accidental = acc
	p.Value = p.Just + acc
	if sharp == nil {
		p.Sharp = p.Accidental >= 0
	} else {
		p.Sharp = *sharp
	}
	return p
}

// Chord represents a chord annotation for beats.
type Chord struct {
	gp3Barres  []Barre
	gp5Auto    *legacyChordShape
	sourceName string
	definition *nativeChordDefinition
	// ShowName controls chord-name visibility. Nil uses the default true value.
	ShowName *bool
	// ShowDiagram controls diagram visibility independently from its contents.
	// Nil uses the existing GP8 default true value.
	ShowDiagram *bool
	// ShowFingering controls fingering visibility independently from diagram visibility.
	// Nil uses the existing GP8 default true value. Direct edits control export.
	ShowFingering *bool
	// FirstFret is the one-based display fret for the diagram. Nil means absent.
	FirstFret *uint8
	Ninth     *ChordAlteration
	Root      *PitchClass
	Fifth     *ChordAlteration
	Extension *ChordExtension
	Bass      *PitchClass
	Tonality  *ChordAlteration
	Add       *bool
	Sharp     *bool
	NewFormat *bool
	Kind      *ChordType
	Eleventh  *ChordAlteration
	Show      *bool
	Name      string
	// Strings contains one fret state per string: -1 is muted, 0 is open, and a
	// positive value is a fretted position. The order is highest to lowest and
	// is authoritative for the diagram width.
	Strings []int8
	// Barres contains authored fingering ranges. Start and End are one-based
	// positions in Strings order. Direct edits are authoritative for export.
	Barres    []Barre
	Omissions []bool
	// Fingerings parallels Strings. FingeringUnknown means no authored
	// assignment. FingeringOpen preserves an authored GPIF None position; the
	// matching string state distinguishes a muted string from an open one. Nil
	// means that the source did not contain fingering positions.
	Fingerings []Fingering
	Length     uint8
}

// Barre represents a single barre.
type Barre struct {
	Fret  int8
	Start int8
	End   int8
}

// readChord reads a chord diagram.
func (s *Song) readChord(c *cursor, stringCount uint8) (Chord, error) {
	ch := Chord{Length: stringCount}
	ch.Strings = make([]int8, stringCount)
	for i := range ch.Strings {
		ch.Strings[i] = -1
	}

	isNew, err := c.readBool()
	if err != nil {
		return ch, err
	}
	ch.NewFormat = &isNew

	if isNew {
		if s.Version.Number[0] == 3 {
			return s.readNewFormatChordV3(c, ch)
		}
		return s.readNewFormatChordV4(c, ch)
	}
	return s.readOldFormatChord(c, ch)
}

func (s *Song) readOldFormatChord(c *cursor, ch Chord) (Chord, error) {
	name, err := c.readIntByteSizeString()
	if err != nil {
		return ch, err
	}
	ch.Name = name
	slots := 6
	if versionGTE(s.Version.Number, [3]byte{4, 0, 6}) {
		slots = 7
	}
	err = readChordFrets(c, &ch, slots, true)
	return ch, err
}

// Old diagrams omit all string slots when there is no first fret.
func readChordFrets(c *cursor, ch *Chord, slots int, old bool) error {
	first, err := c.readInt()
	if err != nil {
		return err
	}
	if first < 0 || first > math.MaxUint8 {
		return fmt.Errorf("invalid first chord fret %d", first)
	}
	if old && first == 0 {
		ch.Strings, ch.Length, ch.FirstFret = nil, 0, nil
		// GP8 opens this as an empty diagram at the owning staff width.
		return nil
	}
	value := uint8(first)
	ch.FirstFret = &value
	for i := range slots {
		fret, readErr := c.readInt()
		if readErr != nil {
			return readErr
		}
		if i < len(ch.Strings) {
			if fret < -1 || fret > math.MaxInt8 {
				return fmt.Errorf("invalid chord fret %d at string %d", fret, i+1)
			}
			ch.Strings[i] = int8(fret)
		}
	}
	return nil
}

func (s *Song) readNewFormatChordV3(c *cursor, ch Chord) (Chord, error) {
	sharp, err := c.readBool()
	if err != nil {
		return ch, err
	}
	ch.Sharp = &sharp
	if skipErr := c.skip(3); skipErr != nil {
		return ch, skipErr
	}
	rootVal, err := c.readInt()
	if err != nil {
		return ch, err
	}
	root := pitchClassFrom(int8(rootVal), nil, ch.Sharp)
	ch.Root = &root
	kindVal, err := c.readInt()
	if err != nil {
		return ch, err
	}
	kind := ChordType(kindVal)
	ch.Kind = &kind
	extVal, err := c.readInt()
	if err != nil {
		return ch, err
	}
	ext := ChordExtension(extVal)
	ch.Extension = &ext
	bassVal, err := c.readInt()
	if err != nil {
		return ch, err
	}
	bass := pitchClassFrom(int8(bassVal), nil, ch.Sharp)
	ch.Bass = &bass
	tonVal, err := c.readInt()
	if err != nil {
		return ch, err
	}
	ton := ChordAlteration(tonVal)
	ch.Tonality = &ton
	add, err := c.readBool()
	if err != nil {
		return ch, err
	}
	ch.Add = &add
	name, err := c.readByteSizeString(22)
	if err != nil {
		return ch, err
	}
	ch.Name = name
	fifthVal, err := c.readInt()
	if err != nil {
		return ch, err
	}
	fifth := ChordAlteration(fifthVal)
	ch.Fifth = &fifth
	ninthVal, err := c.readInt()
	if err != nil {
		return ch, err
	}
	ninth := ChordAlteration(ninthVal)
	ch.Ninth = &ninth
	eleventhVal, err := c.readInt()
	if err != nil {
		return ch, err
	}
	eleventh := ChordAlteration(eleventhVal)
	ch.Eleventh = &eleventh
	if err = readChordFrets(c, &ch, 6, false); err != nil {
		return ch, err
	}
	if err = readChordBarres(&ch, 2, c.readInt); err != nil {
		return ch, err
	}
	ch.gp3Barres = slices.Clone(ch.Barres)
	for i := 0; i < 7; i++ {
		om, omissionErr := c.readBool()
		if omissionErr != nil {
			return ch, omissionErr
		}
		ch.Omissions = append(ch.Omissions, om)
	}
	if skipErr := c.skip(1); skipErr != nil {
		return ch, skipErr
	}
	return ch, nil
}

func (s *Song) readNewFormatChordV4(c *cursor, ch Chord) (Chord, error) {
	sharp, err := c.readBool()
	if err != nil {
		return ch, err
	}
	ch.Sharp = &sharp
	if skipErr := c.skip(3); skipErr != nil {
		return ch, skipErr
	}
	rootByte, err := c.readByte()
	if err != nil {
		return ch, err
	}
	root := pitchClassFrom(int8(rootByte), nil, ch.Sharp)
	ch.Root = &root
	kindByte, err := c.readByte()
	if err != nil {
		return ch, err
	}
	kind := ChordType(kindByte)
	ch.Kind = &kind
	extByte, err := c.readByte()
	if err != nil {
		return ch, err
	}
	ext := ChordExtension(extByte)
	ch.Extension = &ext
	bassVal, err := c.readInt()
	if err != nil {
		return ch, err
	}
	bass := pitchClassFrom(int8(bassVal), nil, ch.Sharp)
	ch.Bass = &bass
	tonVal, err := c.readInt()
	if err != nil {
		return ch, err
	}
	ton := ChordAlteration(tonVal)
	ch.Tonality = &ton
	add, err := c.readBool()
	if err != nil {
		return ch, err
	}
	ch.Add = &add
	name, err := c.readByteSizeString(22)
	if err != nil {
		return ch, err
	}
	ch.Name = name
	fifthByte, err := c.readByte()
	if err != nil {
		return ch, err
	}
	fifth := ChordAlteration(fifthByte)
	ch.Fifth = &fifth
	ninthByte, err := c.readByte()
	if err != nil {
		return ch, err
	}
	ninth := ChordAlteration(ninthByte)
	ch.Ninth = &ninth
	eleventhByte, err := c.readByte()
	if err != nil {
		return ch, err
	}
	eleventh := ChordAlteration(eleventhByte)
	ch.Eleventh = &eleventh
	if err = readChordFrets(c, &ch, 7, false); err != nil {
		return ch, err
	}
	if err = readChordBarres(&ch, 5, c.readByte); err != nil {
		return ch, err
	}
	for i := 0; i < 7; i++ {
		om, omissionErr := c.readBool()
		if omissionErr != nil {
			return ch, omissionErr
		}
		ch.Omissions = append(ch.Omissions, om)
	}
	if skipErr := c.skip(1); skipErr != nil {
		return ch, skipErr
	}
	for i := 0; i < 7; i++ {
		f, fingeringErr := c.readSignedByte()
		if fingeringErr != nil {
			return ch, fingeringErr
		}
		if i < len(ch.Strings) {
			ch.Fingerings = append(ch.Fingerings, Fingering(f))
		}
	}
	show, err := c.readBool()
	if err != nil {
		return ch, err
	}
	ch.Show = &show
	if s.Version.Number[0] == 5 && !show && len(ch.Barres) == 0 && validateGP8FingerPositions(&ch) != nil {
		ch.gp5Auto = &legacyChordShape{slices.Clone(ch.Strings), slices.Clone(ch.Fingerings)}
	}
	return ch, nil
}

// GP3 uses 32-bit fields with two slots. GP4 and GP5 use bytes with five.
func readChordBarres[T int32 | byte](ch *Chord, slots int, read func() (T, error)) error {
	count, err := read()
	if err != nil {
		return err
	}
	if int(count) < 0 || int(count) > slots {
		return fmt.Errorf("invalid barre count %d", count)
	}
	var values [3][5]T
	for field := range values {
		for i := range slots {
			values[field][i], err = read()
			if err != nil {
				return err
			}
		}
	}
	for i := range int(count) {
		fret := values[0][i]
		start, end := min(values[1][i], values[2][i]), max(values[1][i], values[2][i])
		if start < 0 || end > math.MaxInt8 || fret < 0 || fret > math.MaxInt8 {
			return fmt.Errorf("invalid chord barre %d", i)
		}
		ch.Barres = append(ch.Barres, Barre{Fret: int8(fret), Start: int8(start), End: int8(end)})
	}
	return nil
}

// Guitar Pro draws GP3 fret dots without converting raw barre ranges
// into finger assignments. Explicit edits request the GP8 projection.
func (ch *Chord) usesGP3FretDots() bool {
	return len(ch.gp3Barres) > 0 && ch.Fingerings == nil && (ch.ShowFingering == nil || !*ch.ShowFingering) && slices.Equal(ch.Barres, ch.gp3Barres)
}

// A disabled GP5 fingering table may contain meaningless finger bytes
// even on muted and open strings. Preserve the source for public edits.
type legacyChordShape struct {
	strings []int8
	fingers []Fingering
}

func (ch *Chord) gp5FingeringProjection() *Chord {
	src := ch.gp5Auto
	if src == nil || ch.Show == nil || *ch.Show || ch.ShowFingering != nil || len(ch.Barres) != 0 ||
		!slices.Equal(ch.Strings, src.strings) || !slices.Equal(ch.Fingerings, src.fingers) {
		return ch
	}
	// Guitar Pro assigns lower frets first. At the same fret start on
	// the bass side. Leave ambiguous barres and large stretches alone.
	var order []int
	for i := len(ch.Strings) - 1; i >= 0; i-- {
		if ch.Strings[i] > 0 {
			order = append(order, i)
		}
	}
	if len(order) == 0 || len(order) > 4 {
		return ch
	}
	slices.SortStableFunc(order, func(i, j int) int { return int(ch.Strings[i]) - int(ch.Strings[j]) })
	lowest := ch.Strings[order[0]]
	if len(order) > 1 && ch.Strings[order[1]] == lowest {
		return ch
	}
	next := 1
	projected := *ch
	projected.Fingerings = make([]Fingering, len(ch.Strings))
	for i := range projected.Fingerings {
		projected.Fingerings[i] = FingeringOpen
	}
	for i, idx := range order {
		// Skip a finger for a gap if enough remain for the other notes.
		gap := int(ch.Strings[idx] - lowest)
		if gap > 3 {
			return ch
		}
		finger := max(next, min(1+gap, 5-len(order)+i))
		projected.Fingerings[idx] = Fingering(finger)
		next = finger + 1
	}
	return &projected
}
