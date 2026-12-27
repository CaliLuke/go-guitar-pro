// SPDX-License-Identifier: MIT

package goguitarpro

const stratBank = "Strat-Guitar" //nolint:misspell // Native soundbank identifier.

// Guitar Pro 8.1.5 binary import defaults, indexed by General MIDI program.
// Measured by varying the GP5 channel program from 0 to 127 with all
// controllers fixed. Entry 128 is the independent percussion channel.
// Only mixer defaults and effect settings, no soundbank assets.
var legacyPlaybackDefaults = [...]legacyPlaybackProfile{
	0: {"Acoustic Grand Piano", "Orchestra/Keyboard/Acoustic Piano", "German-APiano", "0", "Guitar", "0.57 0.62 0.62 0.63 0.88 0.5 0.68 0.25 0.62 0 0.5", "10", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "1 0 0.76666 0.262626 0.353535 0.474747 0.474747 0.474747 0.474747 0.474747 0.474747 0.474747 0.474747"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.30475 0.4 0.5 0.2"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.4619 0.21427 0.68093"},
	}},
	1: {"Bright Acoustic Piano", "Orchestra/Keyboard/Acoustic Piano", "German-APiano", "0", "Guitar", "0.62 0.68 0.62 0.68 0.79 0.5 0.75 0.28 0.66 0 0.5", "10", false, []nativeEffect{
		{ID: "M13_ModulationDigitalChorus", Parameters: "0.5 0.5 0.5 0.14"},
		{ID: "M09_GraphicEQ15Band", Parameters: "1 0 0.85 0.265306 0.265306 0.387755 0.326531 0.5 0.387755 0.326531 0.387755 0.326531 0.44898 0.755102 0.693878 0.714286 0.673469 0.673469"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.48 0.27 0.25712"},
		{ID: "M03_StudioReverbRoomStudioA", Parameters: "0.74 0.33 0.4 0.87 0"},
	}},
	2: {"Electric Grand Piano", "Orchestra/Keyboard/Acoustic Piano", "German-APiano", "0", "Guitar", "0.62 0.68 0.73 0.67 0.74 0.5 0.72 0.75 0.62 0 0.5", "10", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "1 0 0.45237 0 0.181818 0.383838 0.494949 0.494949 0.424242 0.585859 0.666667 0.787879 0.767677"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "0.81 0.33 0.4 0.5 0.2"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "1 0 0.01904"},
	}},
	3: {"Honky Tonk Piano", "Orchestra/Keyboard/Acoustic Piano", "German-APiano", "0", "Guitar", "0.62 0.85 0.4 0.85 0.68 0.5 0.81 0.79 0.56 0 0.5", "10", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "1 0 0.5 0.494949 0.494949 0.494949 0.494949 0.555556 0.666667 0.646465 0.494949 0.494949 0.494949"},
		{ID: "M05_StudioReverbPlatePercussive", Parameters: "1 0.3 0.4 0.25 0.3"},
		{ID: "A02_ComboAmericanClean", Parameters: "0 0.52 0.73 0.31333 0.16 0 0"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.5 0 0.17614"},
	}},
	4: {"Rhodes Piano", "Orchestra/Keyboard/Electric Piano", "MarkI-EPiano", "0", "Guitar", "0.6 0.62 0.68 0.62 0.6 0.5 0.62 0.25 0.62 0 0.5", "10", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "1 0 0.30949 0.494949 0.494949 0.494949 0.494949 0.494949 0.494949 0.666667 0.69697 0.494949 0.494949"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.30475 0.4 0.5 0.2"},
	}},
	5: {"Chorused Piano", "Orchestra/Keyboard/Electric Piano", "200A-EPiano", "0", "Guitar", "0.56 0.62 0.62 0.61 0.68 0.5 0.62 0.25 0.56 0 0.5", "10", false, []nativeEffect{
		{ID: "M13_ModulationDigitalChorus", Parameters: "0.18 0.78 0.21 0.62"},
		{ID: "M09_GraphicEQ15Band", Parameters: "1 0 0.85 0 0 0.0612245 0.326531 0.5 0.387755 0.326531 0.387755 0.326531 0.510204 0.5 0.510204 0.591837 0.612245 0.673469"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.75 0.63 0.21903"},
		{ID: "M02_StudioReverbHallSmallTheater", Parameters: "1 0.24 0.1 0.06 0.62"},
		{ID: "E22_VibratoVibe", Parameters: "0 0.09 1"},
	}},
	6: {"Harpsichord", "Orchestra/Keyboard/Clavinet", "Harpsichord-Key", "0", "Guitar", "0.56 0.62 0.62 0.61 0.61 0.5 0.62 0.31 0.56 0 0.5", "10", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "0 0 0.5 0 0.0808081 0.575758 0.575758 0.575758 0.575758 0.575758 0.575758 0.575758 0.575758"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.29523 0.4 0.5 0.2"},
	}},
	7: {"Clavinet", "Orchestra/Keyboard/Clavinet", "Harpsichord-Key", "0", "Guitar", "0.56 0.68 0.68 0.62 0.28 0.5 0.62 0.28 0.56 0 0.5", "10", false, []nativeEffect{
		{ID: "E30_EqGEq", Parameters: "0 0.342857 0.5 0.628571 0.857143 0.4 0 0.742857"},
		{ID: "A01_ComboTop30", Parameters: "0.75 0.6 0.34 1 0.2 0.31 0 0"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.62 0.5 0"},
	}},
	8: {"Celesta", "Orchestra/Other/Celesta", "Celesta-Tuned", "0", "Guitar", "0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0 0.5", "17", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "1 0 0.84285 0 0.242424 0.494949 0.494949 0.494949 0.494949 0.494949 0.494949 0.494949 0.494949"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.30476 0.4 0.5 0.2"},
	}},
	9: {"Glockenspiel", "Orchestra/Other/Celesta", "Celesta-Tuned", "0", "Guitar", "0.6 0.66 0.66 0.63 0.74 0.5 0.61 0.32 0.58 0 0.5", "17", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "1 0 0.5 0 0 0 0.161616 0.494949 0.494949 0.494949 0.494949 0.494949 0.494949"},
		{ID: "A02_ComboAmericanClean", Parameters: "0.12 0.5 0.5 0.385 0 0 0"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.5 0.5 0.47142"},
		{ID: "M05_StudioReverbPlatePercussive", Parameters: "0.78 0.3 0.4 0 0.3"},
	}},
	10: {"Music Box", "Orchestra/Other/Vibraphone", "Vibraphone-Tuned", "0", "Guitar", "0.6 0.66 0.66 0.63 0.74 0.5 0.61 0.32 0.58 0 0.5", "17", false, []nativeEffect{
		{ID: "M09_GraphicEQ15Band", Parameters: "1 0 0.5 0.262626 0.262626 0.494949 0.323232 0.494949 0.383838 0.494949 0.383838 0.323232 0.585859 0.494949 0.444444 0.525253 0.666667 0.666667"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.45 0.02 0.38566"},
		{ID: "M03_StudioReverbRoomStudioA", Parameters: "1 0.26 0.4 0.87 0.2"},
		{ID: "E15_ChorusEnsemble", Parameters: "0.29 0.79 0.16"},
		{ID: "M12_DelayDigitalDelay", Parameters: "0.12 0.4 0.08"},
	}},
	11: {"Vibraphone", "Orchestra/Other/Vibraphone", "Vibraphone-Tuned", "0", "Guitar", "0.6 0.66 0.66 0.63 0.74 0.5 0.61 0.32 0.58 0 0.5", "17", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "1 0 0.42378 0.494949 0.494949 0.494949 0.494949 0.494949 0.494949 0.494949 0.494949 0.494949 0.494949"},
		{ID: "E23_TremoloOpto", Parameters: "0.64285 0.13329"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.30476 0.4 0.5 0.2"},
	}},
	12: {"Marimba", "Orchestra/Other/Xylophone", "Xylophone-Tuned", "0", "Guitar", "0.62 0.625 0.085 0.64 0.265 0.5 0.615 0.6 0.625 0 0.5", "17", false, []nativeEffect{
		{ID: "M09_GraphicEQ15Band", Parameters: "1 0 0.5 0 0 0.525253 0.494949 0.555556 0.555556 0.585859 0.484848 0 0.545455 0.444444 0.444444 0.262626 0 0"},
		{ID: "M06_DynamicAnalogDynamic", Parameters: "0 0 0.23 0.43 0.67 0.22 0.39523 0.45618", Bypass: &struct{}{}},
		{ID: "M02_StudioReverbHallSmallTheater", Parameters: "1 0.35 0 0 0.6"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.75237 0.0238 0.24759"},
		{ID: "M02_StudioReverbHallSmallTheater", Parameters: "1 0.2 0.5 0.5 0.37"},
	}},
	13: {"Xylophone", "Orchestra/Other/Xylophone", "Xylophone-Tuned", "0", "Guitar", "0.635 0.65 0.83 0.64 0.225 0.5 0.35 0.105 0.645 0 0.5", "17", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "1 0 0.5 0.494949 0.494949 0.494949 0.494949 0.494949 0.494949 0.494949 0.494949 0.494949 0.494949"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.29523 0.4 0.5 0.2"},
	}},
	14: {"Tubular Bells", "Orchestra/Other/Vibraphone", "Vibraphone-Tuned", "0", "Guitar", "0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0 0.5", "17", false, []nativeEffect{
		{ID: "M13_ModulationDigitalChorus", Parameters: "0.5 0.5 0.5 0.14"},
		{ID: "M09_GraphicEQ15Band", Parameters: "1 0 0.85 0.265306 0.265306 0.387755 0.326531 0.5 0.387755 0.326531 0.387755 0.326531 0.510204 0.5 0.510204 0.591837 0.673469 0.673469"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.45 0 0.16189"},
		{ID: "M03_StudioReverbRoomStudioA", Parameters: "0.73 0.74 0.22 0.09 0.37"},
	}},
	15: {"Dulcimer", "Stringed/Other Stringed Instruments/Banjo", "5-Banjo", "0", "Guitar", "0.62 0.68 0.68 0.62 0.62 0.5 0.61 0.6 0.57 0 0.5", "8", true, []nativeEffect{
		{ID: "E30_EqGEq", Parameters: "0.494949 0.494949 0.494949 0.494949 0.494949 0.494949 0.494949 0.474747"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.5 0.21428 0.32998"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.44 0.4 0.5 0.2"},
	}},
	16: {"Hammond Organ", "Orchestra/Keyboard/Organ", "Jazz-Organ", "0", "Guitar", "0.59 0.645 0.65 0.66 0.74 0.5 0.64 0.175 0.575 0 0.5", "10", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "0 0 0.56661 0.272727 0.333333 0.494949 0.494949 0.494949 1 1 1 1 0.494949"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.30476 0.4 0.5 0.2"},
	}},
	17: {"Percussive Organ", "Orchestra/Keyboard/Organ", "Jazz-Organ", "0", "Guitar", "0.555 0.68 0.68 0.64 0.775 0.5 0.62 0.235 0.545 0 0.5", "10", false, []nativeEffect{
		{ID: "E27_CompressorSorr", Parameters: "0.5 0.6"},
		{ID: "M08_GraphicEQ10Band", Parameters: "1 0 0.575 0 0.262626 0.272727 0.30303 0.323232 0.272727 0.616162 0.30303 0.727273 0.969697"},
		{ID: "A12_SpeakerRotary", Parameters: "0 0.34 0.25 0.5 0.5 0.5 0.5 0.5 0.5 0.4 0.4 0.3 0.7"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.5 0.5 0.65472"},
		{ID: "M03_StudioReverbRoomStudioA", Parameters: "0.62 0.9 0.25 0.4 0.3"},
	}},
	18: {"Rock Organ", "Orchestra/Keyboard/Organ", "Jazz-Organ", "0", "Guitar", "0.67 0.71 0.635 0.34 0.5 0.5 0.665 0.265 0.5 0 0.5", "10", false, []nativeEffect{
		{ID: "E06_DistortionRat", Parameters: "0 1 0.62"},
		{ID: "M08_GraphicEQ10Band", Parameters: "1 0 0.575 0 0.262626 0.272727 0.30303 0.323232 0.272727 0.616162 0.30303 0.727273 0.969697"},
		{ID: "A12_SpeakerRotary", Parameters: "0 0.34 0.25 0.5 0.5 0.5 0.5 0.5 0.5 0.4 0.4 0.3 0.7"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.5 0.5 0.82332"},
		{ID: "M03_StudioReverbRoomStudioA", Parameters: "0.62 1 0.25 0.4 0.3"},
	}},
	19: {"Church Organ", "Orchestra/Keyboard/Organ", "Ballad-Organ", "0", "Guitar", "0.585 0.685 0.75 0.63 0.19 0.5 0.625 0.36 0.565 0 0.5", "10", false, []nativeEffect{
		{ID: "A12_SpeakerRotary", Parameters: "0 0.34 0.25 0.494949 0.5 0.5 0.5 0.5 0.5 0.4 0.4 0.3 0.7"},
		{ID: "M08_GraphicEQ10Band", Parameters: "1 0 0.575 0 0.262626 0.30303 0.30303 0.323232 0.636364 0.616162 0.646465 0.606061 0.363636"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.5 0.5 0.42379"},
		{ID: "M03_StudioReverbRoomStudioA", Parameters: "1 0.6 0.25 0.4 0.3"},
	}},
	20: {"Reed Organ", "Orchestra/Winds/Other Winds", "Oboe-Solo", "0", "Guitar", "0.585 0.685 0.75 0.63 0.19 0.5 0.625 0.36 0.565 0 0.5", "10", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "0 0 0.75 0.625 0.625 0.625 0.625 0.625 0.625 0.625 0.625 0.625 0.625"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.5 0.5 0.47141"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.34 0.4 0.5 0.2"},
	}},
	21: {"Accordion", "Stringed/Acoustic Guitars/Steel Guitar", "Accordion", "0", "Guitar", "0.58 0.685 0.75 0.625 0.185 0.5 0.625 0.36 0.56 0 0.5", "10", false, []nativeEffect{
		{ID: "E30_EqGEq", Parameters: "0.494949 0.494949 0.494949 0.494949 0.494949 0.494949 0.494949 0.676768"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.5 0.5 0.62855"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.43 0.4 0.5 0.2"},
	}},
	22: {"Harmonica", "Orchestra/Winds/Harmonica", "Harmonica", "0", "Guitar", "0.62 0.66 0.58 0.58 0.73 0.5 0.56 0.58 0.62 0 0.5", "15", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "1 1 0.22142 0.494949 0.494949 0.494949 0.494949 0.494949 0.494949 0.494949 0.494949 0.494949 0.494949"},
		{ID: "M01_StudioReverbHallConcertHall", Parameters: "1 0.5 0.3 0.5 0.3 0.05"},
	}},
	23: {"Tango Accordion", "Stringed/Acoustic Guitars/Steel Guitar", "Bandoneon", "0", "Guitar", "0.555 0.68 0.68 0.64 0.775 0.5 0.62 0.235 0.545 0 0.5", "10", false, []nativeEffect{
		{ID: "E30_EqGEq", Parameters: "0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.685714"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.5 0.5 0.69999"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.43 0.4 0.5 0.2"},
	}},
	24: {"Acoustic Guitar (nylon)", "Stringed/Acoustic Guitars/Nylon Guitar", "Concerto-Nylon", "0", "Guitar", "0.67 0.66 0.75 0.66 0.72 0.5 0.67 0.23 0.56 0 0.5", "23", true, []nativeEffect{
		{ID: "E30_EqGEq", Parameters: "0 0.494949 0.494949 0.494949 0.494949 0.494949 0.494949 0.525253"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.5 0.21428 0.79709"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.27713 0.4 0.5 0.2"},
	}},
	25: {"Acoustic Guitar (steel)", "Stringed/Acoustic Guitars/Steel Guitar", "D-Steel", "0", "Guitar", "0.6 0.68 1 0.62 0.75 0.5 0.66 0.18 0.6 0 0.5", "1", true, []nativeEffect{
		{ID: "E30_EqGEq", Parameters: "0.121212 0.484848 0.484848 0.484848 0.484848 0.585859 0.585859 0.69697"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.5 0.23333 0.6142"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.43 0.4 0.5 0.2"},
	}},
	26: {"Electric Guitar (jazz)", "Stringed/Electric Guitars/Jazz Guitar", "ES-Guitar", "0", "Guitar", "0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0 0.5", "24", true, []nativeEffect{
		{ID: "A02_ComboAmericanClean", Parameters: "0.73 0.54 0.58 0.29 0 0 0"},
		{ID: "M01_StudioReverbHallConcertHall", Parameters: "0.5 0.08855 0.09284 0.5 0.6 0"},
		{ID: "E30_EqGEq", Parameters: "0.373737 0.484848 0.484848 0.484848 0.484848 0.323232 0.151515 0.606061"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.53809 0.17619 0.81903"},
	}},
	27: {"Electric Guitar (clean)", "Stringed/Electric Guitars/Clean Guitar", stratBank, "1", "Guitar", "0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0 0.5", "4", true, []nativeEffect{
		{ID: "A01_ComboTop30", Parameters: "0.61 0.59 0.38 0.511667 0.21 0.29 0 0"},
		{ID: "E30_EqGEq", Parameters: "0.161616 0.464646 0.464646 0.464646 0.464646 0.464646 0.464646 0.606061"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.59523 0.15714 0.66187"},
	}},
	28: {"Electric Guitar (muted)", "Stringed/Electric Guitars/Clean Guitar", stratBank, "1", "Guitar", "0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0 0.5", "4", true, []nativeEffect{
		{ID: "A01_ComboTop30", Parameters: "0.61 0.59 0.38 0.511667 0.21 0.29 0 0"},
		{ID: "E30_EqGEq", Parameters: "0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.541667"},
	}},
	29: {"Overdriven Guitar", "Stringed/Electric Guitars/Overdrive Guitar", stratBank, "4", "Guitar", "0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0 0.5", "4", true, []nativeEffect{
		{ID: "E03_OverdriveScreamer", Parameters: "0.84 0.5 0.84"},
		{ID: "A05_StackBritishVintage", Parameters: "0.85 0.67 0.36 0.66 0.52"},
		{ID: "E30_EqGEq", Parameters: "0.494949 0.373737 0.494949 0.40404 0.484848 0.484848 0.484848 0.363636"},
	}},
	30: {"Distortion Guitar_Edit", "Stringed/Electric Guitars/Distortion Guitar", "Classic-Guitar", "2", "Guitar", "0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0 0.5", "24", true, []nativeEffect{
		{ID: "E03_OverdriveScreamer", Parameters: "0.85 0 0.67"},
		{ID: "A06_StackBritishStack", Parameters: "1 0.91 0.67 0.32 0.69 0.51 0.95 0"},
		{ID: "E30_EqGEq", Parameters: "0.171717 0.474747 0.474747 0.474747 0.474747 0.474747 0.474747 0.222222"},
	}},
	31: {"Guitar Harmonics", "Stringed/Electric Guitars/Distortion Guitar", "Classic-Guitar", "2", "Guitar", "0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0 0.5", "24", true, []nativeEffect{
		{ID: "E03_OverdriveScreamer", Parameters: "0.85 0 0.67"},
		{ID: "A06_StackBritishStack", Parameters: "1 0.91 0.67 0.32 0.69 0.51 0.95 0"},
		{ID: "E30_EqGEq", Parameters: "0.494949 0.494949 0.494949 0.494949 0.494949 0.494949 0.494949 0.161616"},
	}},
	32: {"Acoustic Bass", "Stringed/Basses/Acoustic Bass", "Acoustic-Bass", "0", "Bass", "0.56 0.68 0.62 0.61 0.72 0.5 0.66 0.17 0.56 0 0.5", "5", true, []nativeEffect{
		{ID: "E31_EqBEq", Parameters: "0.555556 0.606061 0.494949 0.494949 0.494949 0.494949 0.494949 0.676768"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.21428 0.40475 0.26666"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.44 0.4 0.5 0.2"},
	}},
	33: {"Electric Bass (finger)", "Stringed/Basses/Clean Bass", "Pre-Bass", "0", "Bass", "0.565 0.62 0.565 0.625 0.685 0.5 0.635 0.18 0.575 0 0.5", "5", true, []nativeEffect{
		{ID: "A10_StackClassic", Parameters: "0.45 0 0 0.63 0.37 0.39 0.39 0.54808"},
		{ID: "E31_EqBEq", Parameters: "0.656566 0.59596 0.59596 0.676768 0.666667 0.616162 0.707071 0.181818"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.7 0.64856 0.80469"},
	}},
	34: {"Electric Bass (pick)", "Stringed/Basses/Clean Bass", "Pre-Bass", "0", "Bass", "0.56 0.62 0.56 0.62 0.68 0.5 0.625 0.18 0.565 0 0.5", "5", true, []nativeEffect{
		{ID: "A10_StackClassic", Parameters: "0.45 0 0 0.63 0.37 0.39 0.39 0.71"},
		{ID: "E31_EqBEq", Parameters: "0.656566 0.59596 0.59596 0.676768 0.333333 0.616162 0.707071 0.636364"},
	}},
	35: {"Fretless Bass", "Stringed/Basses/Fretless Bass", "Fretless-Bass", "0", "Bass", "0.56 0.68 0.62 0.61 0.72 0.5 0.66 0.17 0.56 0 0.5", "5", true, []nativeEffect{
		{ID: "A10_StackClassic", Parameters: "0.45 0 0 0.63 0.37 0.39 0.39 0.71"},
		{ID: "E31_EqBEq", Parameters: "0.656566 0.59596 0.59596 0.676768 0.333333 0.616162 0.707071 0.555556"},
	}},
	36: {"Slap Bass 1", "Stringed/Basses/Slap Bass", "Modern-Bass", "3", "Bass", "0.565 0.66 0.755 0.68 0.81 0.5 0.68 0.25 0.55 0 0.5", "5", true, []nativeEffect{
		{ID: "E27_CompressorSorr", Parameters: "0.5 0.6"},
		{ID: "A11_StackAural", Parameters: "0.45 0.786295 0.63 0.707071 0.63 0.616162 0.76 0.333333 0.64 0.767677 0.99 0.834681 0.6"},
		{ID: "M08_GraphicEQ10Band", Parameters: "1 0 0.62 0 0.494949 0.555556 0.555556 0.494949 0.272727 0.494949 0.747475 0.606061 0.686869"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.68 0.11 0.28519"},
	}},
	37: {"Slap Bass 2", "Stringed/Basses/Slap Bass", "Pre-Bass", "0", "Bass", "0.68 0.81 0.97 0.645 0.775 0.5 0.67 0.26 0.615 0 0.5", "5", true, []nativeEffect{
		{ID: "E31_EqBEq", Parameters: "0.0285714 0.542857 0.571429 0.542857 0.6 0 0 0.4"},
		{ID: "A10_StackClassic", Parameters: "0.44 0 0 0.65 0.36 0.05 0.66 1"},
		{ID: "M06_DynamicAnalogDynamic", Parameters: "0 0 0.59 0 0.4 0.6 0.45475 0.46141"},
	}},
	38: {"Synth Bass1", "Stringed/Basses/Synth Bass", "FMSyn-Bass", "0", "Bass", "0.5 0.5 0.53 0.5 0.5 0.5 0.5 0.5 0.52 0 0.5", "12", true, []nativeEffect{
		{ID: "E31_EqBEq", Parameters: "0.494949 0.494949 0.494949 0.494949 0.494949 0.494949 0.494949 0.242424"},
	}},
	39: {"Synth Bass2", "Orchestra/Synth/Bass", "Dep-Bass", "0", "Bass", "0.5 0.5 0.53 0.5 0.5 0.5 0.5 0.5 0.52 0 0.5", "12", true, []nativeEffect{
		{ID: "E31_EqBEq", Parameters: "0.383838 0.525253 0.494949 0.525253 0.494949 0.69697 0.636364 0"},
	}},
	40: {"Violin", "Orchestra/Strings/Violin", "Violin-Solo", "0", "Guitar", "0.6 0.62 0.81 0.62 0.25 0.5 0.62 0.3 0.6 0 0.5", "11", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "1 1 0.96188 0.494949 0.494949 0.494949 0.494949 0.494949 0.363636 0.494949 0.444444 0.808081 0.606061"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.30476 0.4 0.5 0.2"},
	}},
	41: {"Viola", "Orchestra/Strings/Viola", "Viola-Solo", "0", "Guitar", "0.61 0.61 0.87 0.64 0.38 0.5 0.64 0.31 0.57 0 0.5", "11", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "0 0 0.37616 0.494949 0.494949 0.606061 0.414141 0.333333 0.414141 0.494949 0.494949 0.494949 0.494949"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.30476 0.4 0.5 0.2"},
	}},
	42: {"Cello", "Orchestra/Strings/Cello", "Cello-Solo", "0", "Guitar", "0.57 0.66 0.9 0.62 0.81 0.5 0.6 0.26 0.56 0 0.5", "11", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "0 0 0.40476 0.494949 0.494949 0.494949 0.494949 0.494949 0.494949 0.494949 0.494949 0.494949 0.494949"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.30476 0.4 0.5 0.2"},
	}},
	43: {"Contrabass", "Orchestra/Strings/Contrabass", "Contrabass-Solo", "0", "Guitar", "0.58 0.64 0.85 0.61 0.81 0.5 0.64 0.15 0.57 0 0.5", "11", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "1 0 0.47498 0.494949 0.494949 0.494949 0.494949 0.494949 0.494949 0.494949 0.494949 0.494949 0.494949"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.29522 0.4 0.5 0.2"},
	}},
	44: {"Tremolo Strings", "Orchestra/Strings/Violin", "Violin1-Ensemble", "0", "Guitar", "0.6 0.62 0.81 0.62 0.25 0.5 0.62 0.3 0.6 0 0.5", "11", false, []nativeEffect{
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.72 0.5 0.55"},
		{ID: "M08_GraphicEQ10Band", Parameters: "0 0 0.5 0.612245 0.55102 0.489796 0.489796 0.428571 0.306122 0.408163 0.530612 0.55102 0.612245"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.6 0.4 0.5 0.2"},
		{ID: "M09_GraphicEQ15Band", Parameters: "0 0 0.44663 0 0 0 0 0 0.484848 0.545455 0.444444 0.464646 0.424242 0.363636 0.525253 0.606061 0.686869 0.707071"},
		{ID: "M01_StudioReverbHallConcertHall", Parameters: "1 0.6 0.35 0.5 0.6 0"},
	}},
	45: {"Pizzicato Strings", "Orchestra/Strings/Violin", "Violin1-Ensemble-Pizz", "0", "Guitar", "0.6 0.62 0.81 0.62 0.25 0.5 0.62 0.3 0.6 0 0.5", "11", false, []nativeEffect{
		{ID: "E28_PitchOctaver", Parameters: "0.86 0 0.89"},
		{ID: "M08_GraphicEQ10Band", Parameters: "1 1 0.76 0 0 0.367347 0.387755 0.469388 0.714286 0.673469 0.530612 0.387755 0.265306"},
		{ID: "E15_ChorusEnsemble", Parameters: "1 0.24 1"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "1 0.78 0.16617"},
		{ID: "M02_StudioReverbHallSmallTheater", Parameters: "1 0.6 0.27 0.23 0.92"},
	}},
	46: {"Harp", "Orchestra/Strings/Harp", "Harp-Solo", "0", "Guitar", "0.645 0.67 0.83 0.68 0.755 0.5 0.655 0.28 0.615 0 0.5", "10", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "1 0 0.78809 0.616162 0.494949 0.616162 0.616162 0.474747 0.616162 0.616162 0.616162 0.616162 0.616162"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.30476 0.4 0.5 0.2"},
	}},
	47: {"Timpani", "Orchestra/Other/Timpani", "TimpaniHi-Tuned", "0", "Guitar", "0.595 0.665 0.68 0.655 0.775 0.5 0.615 0.355 0.61 0 0.5", "20", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "1 0 0.75 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.5 0.23333 0.5"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.6 0.4 0.5 0.2"},
	}},
	48: {"String Ensemble 1", "Orchestra/Strings/Violin", "Violin1-Ensemble", "0", "Guitar", "0.6 0.62 0.81 0.62 0.25 0.5 0.62 0.3 0.6 0 0.5", "11", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "0 0 0.79523 0.272727 0.444444 0.494949 0.585859 0.494949 0.494949 0.5 0.494949 0.494949 0.494949"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.29523 0.4 0.5 0.2"},
	}},
	49: {"String Ensemble 2", "Orchestra/Strings/Violin", "Violin1-Ensemble", "0", "Guitar", "0.6 0.62 0.81 0.62 0.25 0.5 0.62 0.3 0.6 0 0.5", "11", false, []nativeEffect{
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.72 0.5 0.55"},
		{ID: "M08_GraphicEQ10Band", Parameters: "0 0 0.5 0.612245 0.55102 0.489796 0.489796 0.428571 0.306122 0.408163 0.530612 0.55102 0.612245"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.6 0.4 0.5 0.2"},
		{ID: "M09_GraphicEQ15Band", Parameters: "0 0 0.40856 0 0 0 0 0 0.484848 0.545455 0.444444 0.464646 0.424242 0.363636 0.525253 0.606061 0.686869 0.707071"},
		{ID: "M01_StudioReverbHallConcertHall", Parameters: "1 0.6 0.35 0.5 0.6 0"},
	}},
	50: {"SynthStrings 1", "Orchestra/Strings/Violin", "Violin1-Ensemble", "0", "Guitar", "0.6 0.62 0.81 0.62 0.25 0.5 0.62 0.3 0.6 0 0.5", "11", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "1 0 0.6119 0.666667 0.666667 0.666667 0.666667 0.666667 0.666667 0.494949 0.414141 0.555556 0.444444"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.30476 0.4 0.5 0.2"},
	}},
	51: {"SynthStrings 2", "Orchestra/Strings/Violin", "Lucid-Pad", "0", "Guitar", "0.6 0.62 0.81 0.62 0.25 0.5 0.62 0.3 0.6 0 0.5", "11", false, []nativeEffect{
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.72 0.5 0.55"},
		{ID: "M08_GraphicEQ10Band", Parameters: "1 0 0.5 0.606061 0.545455 0.525253 0.555556 0.525253 0.555556 0.383838 0.444444 0.717172 0.828283"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.6 0.4 0.5 0.2"},
		{ID: "M09_GraphicEQ15Band", Parameters: "0 0 0.36094 0 0 0 0 0 0.484848 0.545455 0.444444 0.464646 0.424242 0.363636 0.333333 0.414141 0 0"},
		{ID: "M01_StudioReverbHallConcertHall", Parameters: "1 0.6 0.35 0.5 0.6 0"},
	}},
	52: {"Choir Aahs", "Orchestra/Other/Singer", "Vocal-Pad", "0", "Guitar", "0.6 0.61 0.75 0.63 1 0.5 0.64 1 0.6 0 0.5", "16", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "1 1 0.25 0.5 0.5 0.5 0.5 0.346939 0.612245 0.632653 0.5 0.693878 0.5"},
		{ID: "M13_ModulationDigitalChorus", Parameters: "0.28 0.5 0.5 0.64"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.5 0.2619 0.5"},
		{ID: "M02_StudioReverbHallSmallTheater", Parameters: "0.85 0.6 0.5 0.5 0.6"},
	}},
	53: {"Voice Oohs", "Orchestra/Other/Singer", "MetaChoir-Pad", "0", "Guitar", "0.6 0.61 0.75 0.63 1 0.5 0.64 1 0.6 0 0.5", "16", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "1 1 0.25 0.5 0.5 0.5 0.5 0.346939 0.612245 0.632653 0.5 0.693878 0.5"},
		{ID: "M13_ModulationDigitalChorus", Parameters: "0.28 0.5 0.5 0.19237"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.87142 0.72857 0.42425"},
		{ID: "M02_StudioReverbHallSmallTheater", Parameters: "1 0.22857 0.5 0.5 0.6"},
	}},
	54: {"Synth Voice", "Orchestra/Other/Singer", "MetaChoir-Pad", "0", "Guitar", "0.6 0.61 0.75 0.63 1 0.5 0.64 1 0.6 0 0.5", "16", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "0 0 0.69044 0.494949 0.494949 0.494949 0.494949 0.494949 0.494949 0.494949 0.585859 0 0.494949"},
		{ID: "E15_ChorusEnsemble", Parameters: "0.15714 0.53808 0"},
	}},
	55: {"Orchestra Hit", "Orchestra/Synth/Pad", "OBStrings-Pad", "0", "Guitar", "0.59 0.64 0.68 0.66 0.89 0.5 0.6 0.25 0.56 0 0.5", "12", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "1 1 0.43095 0.494949 0.494949 0.494949 0.494949 0.747475 0.747475 0.616162 0.666667 0.525253 0.262626"},
		{ID: "M13_ModulationDigitalChorus", Parameters: "0.28 0.68 0.5 1"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.8238 0.15713 0.14522"},
		{ID: "M02_StudioReverbHallSmallTheater", Parameters: "1 0.6 0.5 0.5 0.6"},
	}},
	56: {"Trumpet", "Orchestra/Winds/Trumpet", "Trumpet-Solo", "0", "Guitar", "0.56 0.6 0.36 0.61 0.34 0.5 0.61 0.56 0.56 0 0.5", "13", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "0 0 0.60595 0.494949 0.494949 0.494949 0.494949 0.494949 0.494949 0.494949 0.69697 0.666667 0.494949"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.30476 0.4 0.5 0.2"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.43333 0.18571 0.42378"},
	}},
	57: {"Trombone", "Orchestra/Winds/Trombone", "Trombone-Solo", "0", "Guitar", "0.6 0.63 0.57 0.57 0.67 0.5 0.6 0.25 0.57 0 0.5", "13", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "0 0 0.625 0.583333 0.583333 0.583333 0.583333 0.583333 0.583333 0.583333 0.583333 0.583333 0.583333"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.46189 0.18571 0.45237"},
	}},
	58: {"Tuba", "Orchestra/Winds/Tuba", "BassTuba-Solo", "0", "Guitar", "0.66 0.695 0.495 0.655 0.38 0.5 0.65 0.305 0.64 0 0.5", "13", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "0 0 0.67261 0.494949 0.494949 0.494949 0.494949 0.494949 0.494949 0.69697 0.69697 0.494949 0.494949"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.5 0.19523 0.37614"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.29523 0.4 0.5 0.2"},
	}},
	59: {"Muted Trumpet", "Orchestra/Winds/Trumpet", "Trumpet-Sordino-Solo", "0", "Guitar", "0.56 0.6 0.36 0.61 0.34 0.5 0.61 0.56 0.56 0 0.5", "13", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "0 0 0.625 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.5 0.13809 0.29043"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.29523 0.4 0.5 0.2"},
	}},
	60: {"French Horn", "Orchestra/Winds/Other Winds", "FrenchHorn-Solo", "0", "Guitar", "0.605 0.65 0.7 0.635 0.16 0.5 0.645 0.21 0.57 0 0.5", "13", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "0 0 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.5 0.2238 0.44281"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.21187 0.4 0.5 0.2"},
	}},
	61: {"Brass Section", "Orchestra/Winds/Other Winds", "Trumpet-Ensemble", "0", "Guitar", "0.56 0.6 0.36 0.61 0.34 0.5 0.61 0.56 0.56 0 0.5", "13", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "0 0 0.625 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.5 0.13808 0.33806"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.30476 0.4 0.5 0.2"},
	}},
	62: {"Synth Brass 1", "Orchestra/Synth/Brass", "Simple-Brass", "0", "Guitar", "0.56 0.6 0.36 0.61 0.34 0.5 0.61 0.56 0.56 0 0.5", "13", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "0 0 0.75 0.583333 0.583333 0.583333 0.583333 0.583333 0.583333 0.583333 0.583333 0.583333 0.583333"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.30476 0.4 0.5 0.2"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.5 0.17619 0.36666"},
	}},
	63: {"Synth Brass 2", "Orchestra/Synth/Brass", "Matrix-Brass", "0", "Guitar", "0.56 0.6 0.36 0.61 0.34 0.5 0.61 0.56 0.56 0 0.5", "13", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "1 1 0.52 0.5 0.5 0.5 0.5 0.346939 0.612245 0.632653 0.5 0.693878 0.5"},
		{ID: "M13_ModulationDigitalChorus", Parameters: "0.28 0.5 0.5 1"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.5 0.1238 0.26521"},
		{ID: "M02_StudioReverbHallSmallTheater", Parameters: "0.80475 0.34619 0.11 0 0.6"},
	}},
	64: {"Soprano Sax", "Orchestra/Winds/Saxophone", "Soprano-Sax", "0", "Guitar", "0.575 0.655 0.6 0.62 0.885 0.5 0.625 0.405 0.57 0 0.5", "14", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "0 0 0.666667 0.575758 0.575758 0.575758 0.575758 0.575758 0.575758 0.575758 0.575758 0.575758 0.575758"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.5 0.23332 0.34758"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.29523 0.4 0.5 0.2"},
	}},
	65: {"Alto Sax", "Orchestra/Winds/Saxophone", "Alto-Sax", "0", "Guitar", "0.565 0.655 0.65 0.645 0.965 0.5 0.615 0.275 0.565 0 0.5", "14", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "0 0 0.666667 0.583333 0.583333 0.583333 0.583333 0.583333 0.583333 0.583333 0.583333 0.583333 0.583333"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.30476 0.4 0.5 0.2"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.5 0.16666 0.34761"},
	}},
	66: {"Tenor Sax", "Orchestra/Winds/Saxophone", "Tenor-Sax", "0", "Guitar", "0.595 0.615 0.935 0.635 0.89 0.5 0.615 0.355 0.57 0 0.5", "14", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "0 0 0.666667 0.583333 0.583333 0.583333 0.583333 0.583333 0.583333 0.583333 0.583333 0.583333 0.583333"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.5 0.25234 0.5285"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.17142 0.4 0.5 0.2"},
	}},
	67: {"Baritone Sax", "Orchestra/Winds/Saxophone", "Baritone-Sax", "0", "Guitar", "0.575 0.65 0.655 0.635 0.885 0.5 0.615 0.085 0.555 0 0.5", "14", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "0 0 0.666667 0.583333 0.583333 0.583333 0.583333 0.583333 0.583333 0.583333 0.583333 0.583333 0.583333"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.5 0.23333 0.33808"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.20951 0.4 0.5 0.2"},
	}},
	68: {"Oboe", "Orchestra/Winds/Other Winds", "Oboe-Solo", "0", "Guitar", "0.59 0.62 0.63 0.58 0.88 0.5 0.67 0.4 0.59 0 0.5", "14", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "0 0 0.75 0.625 0.625 0.625 0.625 0.625 0.625 0.625 0.625 0.625 0.625"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.6333 0.17618 0.48086"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.34 0.4 0.5 0.2"},
	}},
	69: {"English Horn", "Orchestra/Winds/Other Winds", "EnglishHorn-Solo", "0", "Guitar", "0.57 0.63 0.75 0.58 0.81 0.5 0.63 0.75 0.56 0 0.5", "14", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "0 0 0.625 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.38569 0.19523 0.5"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.55 0.4 0.5 0.2"},
	}},
	70: {"Bassoon", "Orchestra/Winds/Bassoon", "Bassoon-Solo", "0", "Guitar", "0.58 0.63 0.68 0.64 0.17 0.5 0.57 0.25 0.57 0 0.5", "14", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "0 0 0.666667 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.5 0.20476 0.38571"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.30476 0.4 0.5 0.2"},
	}},
	71: {"Clarinet", "Orchestra/Winds/Clarinet", "Clarinet-Solo", "0", "Guitar", "0.58 0.65 0.74 0.64 0.89 0.5 0.63 0.38 0.55 0 0.5", "14", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "0 0 0.625 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.5 0.19523 0.42378"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.29523 0.4 0.5 0.2"},
	}},
	72: {"Piccolo", "Orchestra/Winds/Flute", "Piccolo-Solo", "0", "Guitar", "0.58 0.61 0.6 0.55 0.28 0.5 0.58 0.23 0.57 0 0.5", "14", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "0 0 0.638333 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.33809 0.21428 0.51903"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.30476 0.4 0.5 0.2"},
	}},
	73: {"Flute", "Orchestra/Winds/Flute", "Flute-Solo", "0", "Guitar", "0.55 0.61 0.79 0.56 0.77 0.5 0.6 0.5 0.58 0 0.5", "15", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "0 0 0.638333 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.38571 0.2238 0.54761"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.30476 0.4 0.5 0.2"},
	}},
	74: {"Recorder", "Orchestra/Winds/Flute", "Recorder-Solo", "0", "Guitar", "0.62 0.66 0.58 0.58 0.73 0.5 0.56 0.58 0.62 0 0.5", "15", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "0 0 0.666667 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.5 0.19523 0.38568"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.6 0.4 0.5 0.2"},
	}},
	75: {"Pan Flute", "Orchestra/Winds/Flute", "Flute-Solo", "0", "Guitar", "0.55 0.61 0.79 0.56 0.77 0.5 0.6 0.5 0.58 0 0.5", "15", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "0 0 0.638333 0.494949 0.494949 0.494949 0.494949 0.494949 0.69697 0.666667 0.69697 0.606061 0.494949"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.5 0.5 0.4714"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.30476 0.4 0.5 0.2"},
	}},
	76: {"Blown Bottle", "Orchestra/Winds/Flute", "Recorder-Solo", "0", "Guitar", "0.62 0.66 0.5 0.62 0.61 0.5 0.65 0.49 0.62 0 0.5", "15", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "0 0 0.666667 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.5 0.29047 0.42377"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.6 0.4 0.5 0.2"},
	}},
	77: {"Shakuhachi", "Orchestra/Winds/Flute", "Flute-Solo", "0", "Guitar", "0.55 0.61 0.79 0.56 0.77 0.5 0.6 0.5 0.58 0 0.5", "15", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "0 0 0.638333 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.29523 0.4 0.5 0.2"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.5 0.16666 0.40476"},
	}},
	78: {"Whistle", "Orchestra/Winds/Flute", "Recorder-Solo", "0", "Guitar", "0.62 0.66 0.58 0.58 0.73 0.5 0.56 0.58 0.62 0 0.5", "15", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "0 0 0.666667 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.5 0.23333 0.40473"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.6 0.4 0.5 0.2"},
	}},
	79: {"Ocarina", "Orchestra/Winds/Flute", "Flute-Solo", "0", "Guitar", "0.55 0.61 0.79 0.56 0.77 0.5 0.6 0.5 0.58 0 0.5", "15", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "0 0 0.638333 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.30476 0.4 0.5 0.2"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.5 0.17619 0.42378"},
	}},
	80: {"Lead 1 (square)", "Orchestra/Synth/Lead", "Classic-Lead", "0", "Guitar", "0.58 0.61 0.4 0.6 0.32 0.5 0.62 0.09 0.57 0 0.5", "12", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "0 0 0.25 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.5 0.23333 0.25235"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.30476 0.4 0.5 0.2"},
	}},
	81: {"Lead 2 (sawtooth)", "Orchestra/Synth/Lead", "Classic-Lead", "0", "Guitar", "0.58 0.61 0.4 0.6 0.32 0.5 0.62 0.09 0.57 0 0.5", "12", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "0 0 0.21189 0.494949 0.363636 0.242424 0.333333 0.494949 0.494949 0.525253 0.717172 0.777778 0.606061"},
		{ID: "E15_ChorusEnsemble", Parameters: "0.35714 0.6619 0.81904"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.30476 0.4 0.5 0.2"},
	}},
	82: {"Lead 3 (calliope)", "Orchestra/Synth/Lead", "Bottle-Pad", "0", "Guitar", "0.58 0.61 0.4 0.6 0.32 0.5 0.62 0.09 0.57 0 0.5", "12", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "0 0 0.13571 0.494949 0.494949 0.494949 0.494949 0.414141 0.494949 0.494949 0.747475 0.69697 0.747475"},
		{ID: "E17_ChorusBChorus", Parameters: "0.3 0.5 0.91427"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.5 0.20476 0.37617"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.30476 0.4 0.5 0.2"},
	}},
	83: {"Lead 4 (chiff)", "Orchestra/Synth/Lead", "Brassy-Lead", "0", "Guitar", "0.58 0.61 0.4 0.6 0.32 0.5 0.62 0.09 0.57 0 0.5", "12", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "0 0 0.13571 0 0 0 0.525253 0 0 0 0 0.494949 0.494949"},
		{ID: "E17_ChorusBChorus", Parameters: "0.1 0.41428 1"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.29523 0.4 0.5 0.2"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.35712 0.21426 0.25231"},
	}},
	84: {"Lead 5 (charang)", "Orchestra/Synth/Lead", "Classic-Lead", "0", "Guitar", "0.58 0.61 0.4 0.6 0.32 0.5 0.62 0.09 0.57 0 0.5", "12", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "1 0 0.25 0 0 0.272727 0.111111 0.494949 0.494949 0.494949 0.494949 0.494949 0.494949"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.5 0.20476 0.16664"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.30476 0.4 0.5 0.2"},
	}},
	85: {"Lead 6 (voice)", "Orchestra/Synth/Lead", "Vox-Pad", "0", "Guitar", "0.58 0.61 0.4 0.6 0.32 0.5 0.62 0.09 0.57 0 0.5", "12", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "1 0 0.27857 0.494949 0.494949 0.272727 0.222222 0.383838 0.494949 0.494949 0.494949 0.494949 0.494949"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.30476 0.4 0.5 0.2"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.5 0.21428 0.45234"},
	}},
	86: {"Lead 7 (fifths)", "Orchestra/Synth/Lead", "Classic-Lead", "0", "Guitar", "0.58 0.61 0.4 0.6 0.32 0.5 0.62 0.09 0.57 0 0.5", "12", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "0 0 0.4619 0.494949 0.494949 0.494949 0.222222 0.222222 0.494949 0.494949 0.494949 0.494949 0.494949"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.30476 0.4 0.5 0.2"},
		{ID: "E16_ChorusString", Parameters: "0.5 1"},
	}},
	87: {"Lead 8 (bass+lead)", "Orchestra/Synth/Lead", "Classic-Lead", "0", "Guitar", "0.58 0.61 0.4 0.6 0.32 0.5 0.62 0.09 0.57 0 0.5", "12", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "1 1 0.24284 0.494949 0.494949 0.494949 0.494949 0.494949 0.494949 0.494949 0.494949 0.494949 0.494949"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.66185 0.11904 0.20475"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.30476 0.4 0.5 0.2"},
	}},
	88: {"Pad 1 (new age)", "Orchestra/Synth/Pad", "Intimacy-Pad", "0", "Guitar", "0.59 0.64 0.68 0.66 0.89 0.5 0.6 0.25 0.56 0 0.5", "12", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "1 1 0.5 0 0 0.414141 0.363636 0.555556 0.494949 0.494949 0.494949 0.494949 0.494949"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.5 0.36664 0.5"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.6857 0.62856 0.9 0.99999"},
	}},
	89: {"Pad 2 (warm)", "Orchestra/Synth/Pad", "Vox-Pad", "0", "Guitar", "0.59 0.64 0.68 0.66 0.89 0.5 0.6 0.25 0.56 0 0.5", "12", false, []nativeEffect{
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.18568 0.64282 0.41181"},
		{ID: "M08_GraphicEQ10Band", Parameters: "0 0 0.64285 0.494949 0.494949 0.494949 0.333333 0.242424 0.494949 0.494949 0.494949 0.494949 0.494949"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "0.99998 0.7619 0.82857 0.5 0.21903"},
	}},
	90: {"Pad 3 (polysynth)", "Orchestra/Synth/Pad", "Brassy-Lead", "0", "Guitar", "0.59 0.64 0.68 0.66 0.89 0.5 0.6 0.25 0.56 0 0.5", "12", false, []nativeEffect{
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.20474 0.85236 0.44046"},
		{ID: "E17_ChorusBChorus", Parameters: "0.3 0.5 0.4"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.6 0.4 0.5 0.2"},
	}},
	91: {"Pad 4 (choir)", "Orchestra/Synth/Pad", "Vocal-Pad", "0", "Guitar", "0.59 0.64 0.68 0.66 0.89 0.5 0.6 0.25 0.56 0 0.5", "12", false, []nativeEffect{
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.64282 0.18569 0.38095"},
		{ID: "M08_GraphicEQ10Band", Parameters: "1 0 0.74759 0.333333 0.494949 0.494949 0.383838 0 0.494949 0.494949 0.414141 0.383838 0.242424"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.6 0.4 0.5 0.2"},
	}},
	92: {"Pad 5 (bowed)", "Orchestra/Synth/Pad", "Lush-Pad", "0", "Guitar", "0.59 0.64 0.68 0.66 0.89 0.5 0.6 0.25 0.56 0 0.5", "12", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "0 0 0.5 0.494949 0.494949 0.494949 0.242424 0.222222 0.494949 0.494949 0.494949 0.0808081 0.494949"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.27142 0.60473 0.99519"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.6 0.4 0.5 0.2"},
	}},
	93: {"Pad 6 (metallic)", "Orchestra/Synth/Pad", "Lucid-Pad", "0", "Guitar", "0.59 0.64 0.68 0.66 0.89 0.5 0.6 0.25 0.56 0 0.5", "12", false, []nativeEffect{
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.5 0.13809 0.64044"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.6 0.4 0.5 0.2"},
	}},
	94: {"Pad 7 (halo)", "Orchestra/Synth/Pad", "Vocal-Pad", "0", "Guitar", "0.59 0.64 0.68 0.66 0.89 0.5 0.6 0.25 0.56 0 0.5", "12", false, []nativeEffect{
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.31903 0.69522 0.52618"},
		{ID: "M08_GraphicEQ10Band", Parameters: "1 0 0.66187 0.494949 0.494949 0.494949 0.414141 0.272727 0.494949 0.494949 0.717172 0.777778 0.888889"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.91428 0.4 0.5 0.55238"},
	}},
	95: {"Pad 8 (sweep)", "Orchestra/Synth/Pad", "Rosin-Pad", "0", "Guitar", "0.59 0.64 0.68 0.66 0.89 0.5 0.6 0.25 0.56 0 0.5", "12", false, []nativeEffect{
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.31903 0.10473 0.39283"},
		{ID: "M08_GraphicEQ10Band", Parameters: "1 0 0.75238 0.494949 0.494949 0.494949 0.414141 0.272727 0.494949 0.494949 0.222222 0.222222 0"},
		{ID: "M05_StudioReverbPlatePercussive", Parameters: "1 0.5 0.3 0.5 0.5"},
	}},
	96: {"FX1 (rain)", "Orchestra/Synth/Sequencer", "Harpy-Seq", "0", "Guitar", "0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0 0.5", "21", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "0 0 0.4619 0.484848 0.484848 0.484848 0.484848 0.484848 0.484848 0.484848 0.484848 0.484848 0.484848"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.30476 0.4 0.5 0.87618"},
	}},
	97: {"FX2 (soundtrack)", "Orchestra/Other/Celesta", "Mini-Pad", "0", "Guitar", "0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0 0.5", "21", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "0 0 0.32618 0.474747 0.474747 0.474747 0.474747 0.474747 0.474747 0.474747 0.474747 0.474747 0.474747"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.30476 0.4 0.5 0.2"},
	}},
	98: {"FX3 (crystal)", "Orchestra/Synth/Sequencer", "Bottle-Pad", "0", "Guitar", "0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0 0.5", "21", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "0 0 0.32619 0.484848 0.484848 0.484848 0.484848 0.484848 0.484848 0.484848 0.484848 0.484848 0.484848"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.30476 0.4 0.5 0.2"},
	}},
	99: {"FX4 (atmosphere)", "Orchestra/Synth/Sequencer", "Rubber-Lead", "0", "Guitar", "0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0 0.5", "21", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "0 0 0.3738 0 0 0 0 0.474747 0.484848 0.484848 0.484848 0.484848 0.484848"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.31428 0.4 0.5 0.7619"},
	}},
	100: {"FX5 (brightness)", "Orchestra/Synth/Lead", "Celesta-Tuned", "0", "Guitar", "0.58 0.61 0.4 0.6 0.32 0.5 0.62 0.09 0.57 0 0.5", "21", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "0 0 0.70476 0 0 0 0.30303 0.494949 0.494949 0.494949 0.494949 0.494949 0.494949"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.30476 0.7238 0.5 0.2"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.73809 0.5 0.5"},
	}},
	101: {"FX6 (goblin)", "Orchestra/Synth/Lead", "Recorder-Solo", "0", "Guitar", "0.58 0.61 0.4 0.6 0.32 0.5 0.62 0.09 0.57 0 0.5", "21", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "0 0 0.44047 0.494949 0.494949 0.494949 0.494949 0.494949 0.494949 0.494949 0.494949 0.494949 0.494949"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.30476 0.4 0.5 0.2"},
	}},
	102: {"FX7 (echoes)", "Orchestra/Synth/Lead", "Recorder-Solo", "0", "Guitar", "0.58 0.61 0.4 0.6 0.32 0.5 0.62 0.09 0.57 0 0.5", "21", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "0 0 0.44047 0.494949 0.494949 0.494949 0.494949 0.494949 0.494949 0.494949 0.494949 0.494949 0.494949"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.30476 0.4 0.5 0.2"},
	}},
	103: {"FX8 (sci-fi)", "Orchestra/Synth/Brass", "Simple-Brass", "0", "Guitar", "0.56 0.6 0.36 0.61 0.34 0.5 0.61 0.56 0.56 0 0.5", "21", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "0 0 0.78809 0.575758 0.575758 0.575758 0.575758 0.575758 0.575758 0.575758 0.575758 0.575758 0.575758"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.30476 0.4 0.5 0.2"},
		{ID: "E24_TremoloBias", Parameters: "0.5 0.44761"},
	}},
	104: {"Sitar", "Stringed/Electric Guitars/Clean Guitar", "Electric-Sitar", "1", "Undefined", "0.62 0.68 0.68 0.62 0.62 0.5 0.61 0.6 0.57 0 0.5", "4", true, []nativeEffect{
		{ID: "A01_ComboTop30", Parameters: "0.61 0.59 0.38 0.511667 0.21 0.29 0 0"},
		{ID: "E30_EqGEq", Parameters: "0.333333 0.444444 0.484848 0.484848 0.484848 0.484848 0.484848 0.666667"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.29523 0.4 0.5 0.2"},
	}},
	105: {"Banjo", "Stringed/Other Stringed Instruments/Banjo", "5-Banjo", "0", "Banjo", "0.62 0.68 0.68 0.62 0.62 0.5 0.61 0.6 0.57 0 0.5", "8", true, []nativeEffect{
		{ID: "E30_EqGEq", Parameters: "0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.685714"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.53809 0.2619 0.34902"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.44 0.4 0.5 0.2"},
	}},
	106: {"Shamisen", "Stringed/Other Stringed Instruments/Ukulele", "CC-Ukulele", "0", "Guitar", "0.58 0.64 0.89 0.64 0.76 0.5 0.62 0.72 0.57 0 0.5", "7", true, []nativeEffect{
		{ID: "E30_EqGEq", Parameters: "0.050505 0.242424 0.161616 0.494949 0.494949 0.494949 0.494949 0.585859"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.5 0.5 0.7"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.44 0.4 0.5 0.2"},
	}},
	107: {"Koto", "Stringed/Other Stringed Instruments/Banjo", "5-Banjo", "0", "Guitar", "0.62 0.68 0.68 0.62 0.62 0.5 0.61 0.6 0.56 0 0.5", "8", true, []nativeEffect{
		{ID: "E30_EqGEq", Parameters: "0 0.363636 0.494949 0.494949 0.494949 0.494949 0.494949 0.858586"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.28095 0.17618 0.5776"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.44 0.4 0.5 0.2"},
	}},
	108: {"Kalimba", "Orchestra/Other/Xylophone", "Xylophone-Tuned", "0", "Guitar", "0.635 0.65 0.83 0.64 0.225 0.5 0.35 0.105 0.645 0 0.5", "17", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "1 0 0.7 0.494949 0.717172 0.494949 0.666667 0.717172 0.69697 0.494949 0.242424 0.444444 0.494949"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.43329 0.21427 0.738"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.29523 0.4 0.5 0.2"},
	}},
	109: {"Bagpipe", "Orchestra/Keyboard/Acoustic Piano", "Bagpipe", "0", "Guitar", "0.58 0.63 0.68 0.64 0.17 0.5 0.57 0.25 0.57 0 0.5", "14", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "0 0 0.666667 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.5 0.15713 0.37616"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.6 0.4 0.5 0.2"},
	}},
	110: {"Fiddle", "Orchestra/Strings/Violin", "Violin-Solo", "0", "Guitar", "0.6 0.62 0.81 0.62 0.25 0.5 0.62 0.3 0.6 0 0.5", "11", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "1 0 0.33809 0.494949 0.494949 0.494949 0.494949 0.777778 0.777778 0.828283 0.747475 0.444444 0.494949"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.33809 0.19523 0.59521"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.29523 0.4 0.5 0.2"},
	}},
	111: {"Shanai", "Orchestra/Keyboard/Acoustic Piano", "Oboe-Solo", "0", "Guitar", "0.55 0.61 0.79 0.56 0.77 0.5 0.6 0.5 0.58 0 0.5", "15", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "1 0 0.45737 0 0 0.161616 0.333333 0.414141 0.69697 0.828283 0.777778 0.525253 0.494949"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.29523 0.4 0.5 0.2"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.32855 0.16666 0.56665"},
	}},
	112: {"Tinkle Bell", "Orchestra/Other/Celesta", "Celesta-Tuned", "0", "Guitar", "0.635 0.65 0.83 0.64 0.225 0.5 0.35 0.105 0.645 0 0.5", "17", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "1 1 0.75 0 0 0.585859 0.666667 0.474747 0.666667 0.666667 0.666667 0.666667 0.666667"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.33809 0.17619 0.66189"},
	}},
	113: {"Agogo", "Orchestra/Other/Celesta", "Xylophone-Tuned", "0", "Guitar", "0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0 0.5", "19", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "1 0 0.73095 0.131313 0.222222 0.272727 0.666667 0.666667 0.666667 0.666667 0.666667 0.666667 0.666667"},
	}},
	114: {"Steel Drums", "Orchestra/Other/Vibraphone", "Vibraphone-Tuned", "0", "Guitar", "0.6 0.66 0.66 0.63 0.74 0.5 0.61 0.32 0.58 0 0.5", "17", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "1 0 0.75 0 0.242424 0.242424 0.30303 0.494949 0.494949 0.494949 0.494949 0.494949 0.494949"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.5 0.12856 0.43331"},
	}},
	115: {"Woodblock", "Orchestra/Other/Xylophone", "Xylophone-Tuned", "0", "Guitar", "0.635 0.65 0.83 0.64 0.225 0.5 0.35 0.105 0.645 0 0.5", "19", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "1 0 0.68332 0.616162 0.616162 0.616162 0.616162 0.777778 0.717172 0.616162 0.272727 0.222222 0.616162"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.52856 0.14761 0.45236"},
	}},
	116: {"Taiko Drum", "Orchestra/Other/Xylophone", "Xylophone-Tuned", "0", "Guitar", "0.635 0.65 0.83 0.64 0.225 0.5 0.35 0.105 0.645 0 0.5", "20", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "1 0 0.75 0.625 0.625 0.625 0.625 0.625 0.625 0.625 0.625 0.625 0.625"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.57618 0.54759 0.26185"},
	}},
	117: {"Melodic Tom", "Orchestra/Other/Xylophone", "Xylophone-Tuned", "0", "Guitar", "0.635 0.65 0.83 0.64 0.225 0.5 0.35 0.105 0.645 0 0.5", "20", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "1 0 0.7595 0.616162 0.616162 0.616162 0.616162 0.616162 0.616162 0.616162 0.414141 0.383838 0.191919"},
	}},
	118: {"Synth Drum", "Orchestra/Other/Xylophone", "Xylophone-Tuned", "0", "Guitar", "0.635 0.65 0.83 0.64 0.225 0.5 0.35 0.105 0.645 0 0.5", "20", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "1 0 0.70238 0.616162 0.616162 0.616162 0.616162 0.616162 0.616162 0.616162 0.616162 0.616162 0.616162"},
	}},
	119: {"Reverse Cymbal", "Orchestra/Other/Celesta", "Celesta-Tuned", "0", "Guitar", "0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0 0.5", "19", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "1 1 0.90238 0 0 0.525253 0.666667 0.666667 0.666667 0.666667 0.666667 0.666667 0.666667"},
	}},
	120: {"Guitar Fret Noise", "Stringed/Acoustic Guitars/Steel Guitar", "D-Steel", "0", "Undefined", "0.6 0.68 1 0.62 0.75 0.5 0.66 0.18 0.6 0 0.5", "21", true, []nativeEffect{
		{ID: "E30_EqGEq", Parameters: "0 0.333333 0.494949 0.494949 0.494949 0.494949 0.494949 0.555556"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.5 0.5 0.75238"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.43 0.4 0.5 0.2"},
	}},
	121: {"Breathe Noise", "Orchestra/Keyboard/Acoustic Piano", "Recorder-Solo", "0", "Guitar", "0.62 0.66 0.58 0.58 0.73 0.5 0.56 0.58 0.62 0 0.5", "21", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "0 0 0.47141 0.272727 0.333333 0.494949 0 0 0.131313 0 0.272727 0.969697 1"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.5 0.21428 0.10949"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.6 0.4 0.5 0.2"},
	}},
	122: {"Seashore", "Orchestra/Keyboard/Acoustic Piano", "Recorder-Solo", "0", "Guitar", "0.62 0.66 0.58 0.58 0.73 0.5 0.56 0.58 0.62 0 0.5", "21", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "1 0 0.3238 0 0.191919 0.111111 0.363636 0.494949 0.494949 0.494949 0.888889 0.666667 0.494949"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.5 0.5 0.7"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.6 0.4 0.5 0.2"},
	}},
	123: {"Birdtweet", "Orchestra/Keyboard/Acoustic Piano", "Recorder-Solo", "0", "Guitar", "0.62 0.66 0.58 0.58 0.73 0.5 0.56 0.58 0.62 0 0.5", "21", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "1 1 0.47618 0 0 0 0 0.474747 0.494949 0.494949 0.494949 0.494949 0.494949"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.5 0.31904 0.5"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.6 0.4 0.5 0.2"},
	}},
	124: {"Telephone Ring", "Drums/Idiophone Percussion/Maracas", "Celesta-Tuned", "0", "Guitar", "0.62 0.66 0.58 0.58 0.73 0.5 0.56 0.58 0.62 0 0.5", "21", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "0 0 0.73095 0.494949 0.575758 0.575758 0.575758 0.575758 0.575758 0.575758 0.575758 0.575758 0.575758"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.29523 0.4 0.5 0.2"},
	}},
	125: {"Helicopter_edit", "Orchestra/Keyboard/Acoustic Piano", "Recorder-Solo", "0", "Guitar", "0.62 0.66 0.58 0.58 0.73 0.5 0.56 0.58 0.62 0 0.5", "21", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "0 0 0.33332 0.494949 0.494949 0.494949 0.494949 0.494949 0.494949 0.494949 0.494949 0.494949 0.494949"},
		{ID: "M07_DynamicClassicDynamic", Parameters: "0.5 0.19523 0.46187"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.6 0.4 0.5 0.2"},
	}},
	126: {"Applause", "Drums/Idiophone Percussion/Hand Clap", "GroupHandClap-Percu", "0", "Guitar", "0.62 0.66 0.58 0.58 0.73 0.5 0.56 0.58 0.62 0 0.5", "21", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "0 0 0.5 0.494949 0.616162 0.616162 0.616162 0.616162 0.616162 0.616162 0.616162 0.616162 0.616162"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.30476 0.4 0.5 0.2"},
	}},
	127: {"Gunshot", "Drums/Idiophone Percussion/Maracas", "TimpaniHi-Tuned", "0", "Guitar", "0.595 0.665 0.68 0.655 0.775 0.5 0.615 0.355 0.61 0 0.5", "21", false, []nativeEffect{
		{ID: "M08_GraphicEQ10Band", Parameters: "0 0 0.79761 0.494949 0.575758 0.575758 0.575758 0.575758 0.575758 0.575758 0.575758 0.575758 0.575758"},
		{ID: "M04_StudioReverbRoomAmbience", Parameters: "1 0.29523 0.4 0.5 0.2"},
	}},
	128: {"Drum Kit", "Drums/Drums/Drumkit", "Drumkit-Master", "0", "Undefined", "0.605 0.65 0.845 0.655 0.865 0.585 0.62 0.09 0.57 0 0.5", "18", false, []nativeEffect{
		{ID: "M06_DynamicAnalogDynamic", Parameters: "0 0 0.75189 0.38 0.29046 0.4 0.6057 0.5"},
		{ID: "M08_GraphicEQ10Band", Parameters: "0 0 0.3547 0.343434 0.393939 0.545455 0.474747 0.383838 0.343434 0.363636 0.525253 0.606061 0.686869"},
		{ID: "M05_StudioReverbPlatePercussive", Parameters: "1 0.13 0.3 0.5 0.5"},
	}},
}
