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
  video_id: string;
  thumbnail: Thumbnail;
  published: string;
  view_count: string;
  length: string;
};

export type Thumbnail = {
  url: string;
  width: number;
  height: number;
};
