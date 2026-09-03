export type GetYtSearchSuggestionsRequest = {
  searchQuery: string;
};

export type GetYtSearchSuggestionsResponse = {
  suggestions: string[];
};

export type GetYtSearchResultsRequest = {
  searchQuery: string;
  pageToken?: string;
};

export type GetYtSearchResultsResponse = {
  videos: Video[];
  nextPageToken: string;
};

export type Video = {
  title: string;
  videoId: string;
  thumbnail: Thumbnail;
  published: string;
  viewCount: string;
  length: string;
};

export type VideoWithPageToken = Video & { pageToken: string };

export type Thumbnail = {
  url: string;
  width: number;
  height: number;
};
