package service

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Service interface {
	GetSearchSuggestions(ctx context.Context, query string) ([]string, error)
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

func NewService() service {
	return service{}
}
