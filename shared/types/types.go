package types

import (
	"github.com/mgiks/gether/shared/proto/yt"
)

type ConnCloser interface {
	CloseConn() error
}

type Videos []Video

func (v Videos) ToProto() []*yt.Video {
	vids := make([]*yt.Video, len(v))
	for i, vid := range v {
		vids[i] = vid.ToProto()
	}
	return vids
}

type Video struct {
	Title   string `json:"title"`
	VideoId string `json:"videoId"`
}

func (v Video) ToProto() *yt.Video {
	return &yt.Video{
		Title:   v.Title,
		VideoId: v.VideoId,
	}
}
