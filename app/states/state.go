package states

type State interface {
	Show()
	Hide()
	Draw(delta float64)
	Dispose()
}

type RecordingState interface {
	State
	Update(delta float64) bool
	GetTime() float64
	GetTimeOffset() float64
	GetRunningTime() float64
}
