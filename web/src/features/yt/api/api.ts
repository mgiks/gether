import { BACKEND_API_URL } from "../../../consts";
import { apiCall } from "../../../utils/api";
import type {
  GetYtSearchResultsRequest,
  GetYtSearchResultsResponse,
  GetYtSearchSuggestionsRequest,
  GetYtSearchSuggestionsResponse,
} from "../types/api";

const YT_API_ENDPOINT = "yt";

export async function getYtSearchSuggestions(
  request: GetYtSearchSuggestionsRequest,
  signal: AbortSignal,
) {
  return apiCall<GetYtSearchSuggestionsResponse>(
    `${BACKEND_API_URL}/${YT_API_ENDPOINT}/search/suggestions?query=${request.searchQuery}`,
    {
      method: "GET",
      signal,
    },
  );
}

export async function getYtSearchResults(request: GetYtSearchResultsRequest) {
  if (request.pageToken !== undefined) {
    return apiCall<GetYtSearchResultsResponse>(
      `${BACKEND_API_URL}/${YT_API_ENDPOINT}/search/results?query=${request.searchQuery}&page_token=${request.pageToken}`,
      {
        method: "GET",
      },
    );
  }

  return apiCall<GetYtSearchResultsResponse>(
    `${BACKEND_API_URL}/${YT_API_ENDPOINT}/search/results?query=${request.searchQuery}`,
    {
      method: "GET",
    },
  );
}
