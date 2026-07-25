package videoplaystate

type VideoPlayState string

const (
	VideoUnstarted VideoPlayState = "unstarted"
	VideoPlaying   VideoPlayState = "playing"
	VideoPaused    VideoPlayState = "paused"
	VideoEnded     VideoPlayState = "ended"
)
