import { getYtSearchSuggestions } from "../api/api";
import { decodeHtml } from "../utils/decodeHtml";

export function useYtSearchSuggestions() {
  const getSuggestions = async (query: string, signal: AbortSignal) =>
    (await getYtSearchSuggestions({ searchQuery: query }, signal)).data.suggestions.map(
      (suggestion) => decodeHtml(suggestion),
    );
  return { getSuggestions };
}
