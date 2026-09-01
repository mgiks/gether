import { getYtSearchResults } from "../api/api";

export function useYtSearchResults() {
  const getResultsForQuery = (query: string) => {
    let pageToken = "";
    let nextPageExists = true;

    const nextResults = async function () {
      if (!nextPageExists) {
        return [];
      }

      const data = (await getYtSearchResults({ searchQuery: query, pageToken: pageToken })).data;

      if (!data.nextPageToken) {
        nextPageExists = false;
      }

      pageToken = data.nextPageToken;

      return data.videos;
    };

    return { nextResults };
  };

  return { getResultsForQuery };
}
