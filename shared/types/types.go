package types

type ConnCloser interface {
	CloseConn() error
}

type VideoPlayState string

const (
	VideoUnstarted VideoPlayState = "unstarted"
	VideoPlaying   VideoPlayState = "playing"
	VideoPaused    VideoPlayState = "paused"
	VideoEnded     VideoPlayState = "ended"
)
