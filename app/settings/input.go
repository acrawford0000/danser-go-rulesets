package settings

var Input = initInput()

func initInput() *input {
	return &input{
		LeftKey:              "Z",
		RightKey:             "X",
		RestartKey:           "`",
		SmokeKey:             "C",
		ScreenshotKey:        "F2",
		MouseButtonsDisabled: true,
		MouseHighPrecision:   false,
		MouseSensitivity:     1,
		Taiko:                &taikoInput{LeftRim: "D", LeftCentre: "F", RightCentre: "J", RightRim: "K"},
		Mania: &maniaInput{
			OneKey: "SPACE", TwoKeys: "F, J", ThreeKeys: "F, SPACE, J",
			FourKeys: "D, F, J, K", FiveKeys: "D, F, SPACE, J, K", SixKeys: "S, D, F, J, K, L",
			SevenKeys: "S, D, F, SPACE, J, K, L", EightKeys: "A, S, D, F, J, K, L, ;",
			NineKeys: "A, S, D, F, SPACE, J, K, L, ;", TenKeys: "A, S, D, F, G, H, J, K, L, ;",
			ScrollSpeed: 1,
		},
		Catch:  &catchInput{Left: "LEFT", Right: "RIGHT", Dash: "LSHIFT"},
		Replay: &replayInput{PlayPause: "SPACE", PreviousBeat: "LEFT", NextBeat: "RIGHT"},
	}
}

type input struct {
	LeftKey              string  `key:"true"`
	RightKey             string  `key:"true"`
	RestartKey           string  `key:"true"`
	SmokeKey             string  `key:"true"`
	ScreenshotKey        string  `key:"true"`
	MouseButtonsDisabled bool    `label:"Disable mouse buttons"`
	MouseHighPrecision   bool    `label:"Mouse raw input"`
	MouseSensitivity     float64 `label:"Raw input sensitivity" min:"0.4" max:"6"`
	Taiko                *taikoInput
	Mania                *maniaInput
	Catch                *catchInput
	Replay               *replayInput `label:"Replay controls"`
}

type replayInput struct {
	PlayPause    string `key:"true" label:"Play / pause"`
	PreviousBeat string `key:"true" label:"One beat backward"`
	NextBeat     string `key:"true" label:"One beat forward"`
}

type maniaInput struct {
	OneKey      string  `label:"1K bindings"`
	TwoKeys     string  `label:"2K bindings (comma separated)"`
	ThreeKeys   string  `label:"3K bindings (comma separated)"`
	FourKeys    string  `label:"4K bindings (comma separated)"`
	FiveKeys    string  `label:"5K bindings (comma separated)"`
	SixKeys     string  `label:"6K bindings (comma separated)"`
	SevenKeys   string  `label:"7K bindings (comma separated)"`
	EightKeys   string  `label:"8K bindings (comma separated)"`
	NineKeys    string  `label:"9K bindings (comma separated)"`
	TenKeys     string  `label:"10K bindings (comma separated)"`
	ScrollSpeed float64 `label:"Scroll speed" min:"0.25" max:"4"`
	Upscroll    bool
	Offset      int `label:"Gameplay offset (ms)" min:"-300" max:"300"`
}

func (m *maniaInput) Bindings(keys int) string {
	return [...]string{"", m.OneKey, m.TwoKeys, m.ThreeKeys, m.FourKeys, m.FiveKeys, m.SixKeys, m.SevenKeys, m.EightKeys, m.NineKeys, m.TenKeys}[keys]
}

type catchInput struct {
	Left   string `key:"true"`
	Right  string `key:"true"`
	Dash   string `key:"true"`
	Offset int    `label:"Gameplay offset (ms)" min:"-300" max:"300"`
}

type taikoInput struct {
	LeftRim     string `label:"Left rim" key:"true"`
	LeftCentre  string `label:"Left centre" key:"true"`
	RightCentre string `label:"Right centre" key:"true"`
	RightRim    string `label:"Right rim" key:"true"`
	Offset      int    `label:"Gameplay offset (ms)" min:"-300" max:"300"`
}
