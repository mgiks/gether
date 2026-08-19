package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/mgiks/gether/shared/proto/yt"
	"github.com/tidwall/gjson"
)

type Service interface {
	GetSearchSuggestions(ctx context.Context, query string) ([]string, error)
	GetSearchResults(ctx context.Context, query, pageToken string) (videos Videos, nextPageToken string, err error)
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
	Title     string    `json:"title"`
	VideoId   string    `json:"videoId"`
	Thumbnail Thumbnail `json:"thumbnail"`
	Published string    `json:"published"`
	ViewCount string    `json:"viewCount"`
	Length    string    `json:"length"`
}

type Thumbnail struct {
	Url    string  `json:"url"`
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
}

func (v Video) ToProto() *yt.Video {
	return &yt.Video{
		Title:   v.Title,
		VideoId: v.VideoId,
		Thumbnail: &yt.Thumbnail{
			Url:    v.Thumbnail.Url,
			Width:  v.Thumbnail.Width,
			Height: v.Thumbnail.Height,
		},
		Published: v.Published,
		ViewCount: v.ViewCount,
		Length:    v.Length,
	}
}

type service struct{}

func (s service) GetSearchSuggestions(ctx context.Context, query string) ([]string, error) {
	const ytSearchSuggestionsUrl = "https://suggestqueries-clients6.youtube.com/complete/search"

	ctx, cancel := context.WithTimeout(ctx, time.Second*10)
	defer cancel()

	r, err := http.NewRequestWithContext(ctx, "GET", ytSearchSuggestionsUrl+
		"?client="+"youtube"+
		"&ds="+"yt"+
		"&gl="+"us"+
		"&q="+url.QueryEscape(query)+
		"&xhr="+"t",
		nil,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	r.Header.Add("Origin", "https://www.youtube.com")
	r.Header.Add("Referer", "https://www.youtube.com")

	resp, err := http.DefaultClient.Do(r)
	if err != nil {
		return nil, fmt.Errorf("failed get response: %w", err)
	}

	if !(200 <= resp.StatusCode && resp.StatusCode <= 299) {
		return nil, fmt.Errorf("failed to get ok response")
	}

	contentTypeHeader := resp.Header.Get("Content-Type")
	contentType, _, _ := strings.Cut(contentTypeHeader, "; ")
	if contentType == "" || contentType != "application/json" {
		return nil, fmt.Errorf("got non json response: 'Content-Type' header is %v", contentTypeHeader)
	}

	body, err := io.ReadAll(resp.Body)
	defer resp.Body.Close()

	if err != nil {
		return nil, fmt.Errorf("failed to read body of the response: %w", err)
	}

	var parsedBody []any
	if err := json.Unmarshal(body, &parsedBody); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response body: %w", err)
	}

	rawSuggestions, ok := parsedBody[1].([]any)
	if !ok {
		return nil, fmt.Errorf("failed to type assert raw suggestions")
	}

	suggestions := []string{}
	for _, val := range rawSuggestions {
		rawSuggestion, ok := val.([]any)
		if !ok {
			continue
		}
		suggestion, ok := rawSuggestion[0].(string)
		if !ok {
			continue
		}
		suggestions = append(suggestions, suggestion)
	}

	return suggestions, nil
}

func (s service) GetSearchResults(ctx context.Context, query, pageToken string) (vids Videos, nextPageToken string, err error) {
	const ytSearchResultsUrl = "https://www.youtube.com/youtubei/v1/search?prettyPrint=false"

	body := ytSearchReqBody{}
	if pageToken == "" {
		body.Query = query
	} else {
		body.Continuation = pageToken
	}
	body.prepare()

	b, err := json.Marshal(body)
	if err != nil {
		return nil, "", fmt.Errorf("failed to marshal json: %w", err)
	}

	r, err := http.NewRequest("POST", ytSearchResultsUrl, bytes.NewReader(b))
	if err != nil {
		return nil, "", fmt.Errorf("failed to create request: %w", err)
	}

	r.Header.Add("Origin", "https://www.youtube.com")
	r.Header.Add("Referer", "https://www.youtube.com")
	r.Header.Add("X-YouTube-Client-Name", "1")
	r.Header.Add("X-YouTube-Client-Version", "2.20260901.00.00")
	r.Header.Add("Cookie", "SOCS=CAE=")

	resp, err := http.DefaultClient.Do(r)
	if err != nil {
		return nil, "", fmt.Errorf("failed to make request: %w", err)
	}

	defer resp.Body.Close()
	payload, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "", fmt.Errorf("failed to read response body: %w", err)
	}

	if pageToken == "" {
		return parseRespWithoutToken(string(payload))
	} else {
		return parseRespWithToken(string(payload))
	}
}

func NewService() service {
	return service{}
}

type ytSearchReqBody struct {
	Context      ctx    `json:"context"`
	Query        string `json:"query,omitempty"`
	Continuation string `json:"continuation,omitempty"`
}

type ctx struct {
	Client  client  `json:"client"`
	Request request `json:"request"`
	User    user    `json:"user"`
}

type client struct {
	Hl               string `json:"hl"`
	Gl               string `json:"gl"`
	ClientName       string `json:"clientName"`
	ClientVersion    string `json:"clientVersion"`
	OriginalUrl      string `json:"originalUrl"`
	Platform         string `json:"platform"`
	UtcOffsetMinutes uint64 `json:"utcOffsetMinutes"`
}

type request struct {
	InternalExperimentFlags []string `json:"internalExperimentFlags"`
	UseSsl                  bool     `json:"useSsl"`
}

type user struct {
	LockedSafetyMode bool `json:"lockedSafetyMode"`
}

func (b *ytSearchReqBody) prepare() {
	b.Context = ctx{
		Client: client{
			Hl:               "en-US",
			Gl:               "US",
			ClientName:       "WEB",
			ClientVersion:    "2.20260901.00.00",
			OriginalUrl:      "https://www.youtube.com",
			UtcOffsetMinutes: 0,
			Platform:         "DESKTOP",
		},
		Request: request{
			InternalExperimentFlags: []string{},
			UseSsl:                  true,
		},
		User: user{
			LockedSafetyMode: false,
		},
	}
}

func parseRespWithoutToken(jsonResp string) (vids Videos, nextPageToken string, err error) {
	contents := gjson.Get(jsonResp, "contents"+
		".twoColumnSearchResultsRenderer"+
		".primaryContents"+
		".sectionListRenderer"+
		".contents",
	)

	return parseContents(contents.Raw)
}

func parseRespWithToken(jsonResp string) (vids Videos, nextPageToken string, err error) {
	contents := gjson.Get(jsonResp, "onResponseReceivedCommands"+
		".#(appendContinuationItemsAction)"+
		".appendContinuationItemsAction"+
		".continuationItems",
	)

	return parseContents(contents.Raw)
}

func parseContents(jsonContents string) (vids Videos, nextPageToken string, err error) {
	vidContents := gjson.Get(jsonContents, "#(itemSectionRenderer).itemSectionRenderer.contents").Array()

	vids = []Video{}
	for _, c := range vidContents {
		var vid = Video{}

		titleData := gjson.Get(c.Raw, "videoRenderer.title.runs").Array()
		if len(titleData) == 0 {
			continue
		}
		for _, t := range titleData {
			vid.Title = gjson.Get(t.Raw, "text").String()
		}

		vid.VideoId = gjson.Get(c.Raw, "videoRenderer.videoId").String()
		vid.Published = gjson.Get(c.Raw, "videoRenderer.publishedTimeText.simpleText").String()
		vid.ViewCount = gjson.Get(c.Raw, "videoRenderer.shortViewCountText.simpleText").String()
		vid.Length = gjson.Get(c.Raw, "videoRenderer.lengthText.simpleText").String()

		thumbNail := gjson.Get(c.Raw, "videoRenderer.thumbnail.thumbnails.0")
		vid.Thumbnail = Thumbnail{
			Url:    gjson.Get(thumbNail.Raw, "url").String(),
			Width:  gjson.Get(thumbNail.Raw, "width").Float(),
			Height: gjson.Get(thumbNail.Raw, "height").Float(),
		}

		vids = append(vids, vid)
	}

	nextPageToken = gjson.Get(jsonContents, "#(continuationItemRenderer).continuationItemRenderer.continuationEndpoint.continuationCommand.token").String()

	return
}
