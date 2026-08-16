import { BACKEND_API_URL } from "../../../consts";
import { apiCall } from "../../../utils/api";
import type { GetYtSearchSuggestionsRequest, GetYtSearchSuggestionsResponse } from "../types/api";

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
