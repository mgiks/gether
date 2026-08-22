import { getYtSearchSuggestions } from "../api/api";

export function useYtSearchSuggestions() {
  const getSuggestions = async (query: string, signal: AbortSignal) =>
    (await getYtSearchSuggestions({ searchQuery: query }, signal)).data.suggestions;
  return { getSuggestions };
}
