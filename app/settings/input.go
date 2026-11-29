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
}

type taikoInput struct {
	LeftRim     string `label:"Left rim" key:"true"`
	LeftCentre  string `label:"Left centre" key:"true"`
	RightCentre string `label:"Right centre" key:"true"`
	RightRim    string `label:"Right rim" key:"true"`
	Offset      int    `label:"Gameplay offset (ms)" min:"-300" max:"300"`
}
