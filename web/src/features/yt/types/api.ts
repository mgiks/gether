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
  next_page_token: string;
};

export type Video = {
  title: string;
  videoId: string;
  thumbnail: Thumbnail;
  published: string;
  viewCount: string;
  length: string;
};

export type Thumbnail = {
  url: string;
  width: number;
  height: number;
};
