import { getYtSearchResults } from "../api/api";
import type { VideoWithPageToken } from "../types/api";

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

      const curPageToken = pageToken;
      pageToken = data.nextPageToken;

      const videos: VideoWithPageToken[] = [];

      data.videos.forEach((vid) => videos.push({ ...vid, pageToken: curPageToken }));

      return videos;
    };

    return { nextResults };
  };

  return { getResultsForQuery };
}
