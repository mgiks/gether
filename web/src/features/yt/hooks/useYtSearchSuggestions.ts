import { getYtSearchSuggestions } from "../api/api";

export function useYtSearchSuggestions() {
  const getSuggestions = async (query: string) =>
    (await getYtSearchSuggestions({ searchQuery: query })).data.suggestions;
  return { getSuggestions };
}
