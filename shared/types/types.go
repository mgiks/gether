package types

import (
	"fmt"

	"github.com/mgiks/gether/shared/proto/yt"
)

type ConnCloser interface {
	CloseConn() error
}

type Videos []Video

func (v Videos) ToProto() []*yt.Video {
	vids := make([]*yt.Video, len(v))
	fmt.Println(v)
	for i, vid := range v {
		vids[i] = vid.ToProto()
	}
	return vids
}

type Video struct {
	Title string `json:"title"`
}

func (v Video) ToProto() *yt.Video {
	return &yt.Video{
		Title: v.Title,
	}
}
