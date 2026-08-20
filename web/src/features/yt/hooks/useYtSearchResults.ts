import { useRef } from "react";
import { getYtSearchResults } from "../api/api";
import type { GetYtSearchResultsResponse } from "../types/api";

export function useYtSearchResults() {
  const currentQueryRef = useRef("");
  const pageTokensRef = useRef<string[]>([]);

  const getResults = async (query: string, pageIndex: number) => {
    if (query === "") {
      throw new Error("empty query");
    }

    if (pageIndex < 0) {
      throw new Error("invalid page index", {
        cause: "pageIndex is less than 0",
      });
    }

    if (pageIndex > 0 && pageIndex > pageTokensRef.current.length) {
      throw new Error(
        `page with index ${pageIndex} hasn't been loaded yet: last loaded page is index ${pageTokensRef.current.length}`,
      );
    }

    if (currentQueryRef.current !== "" && query !== currentQueryRef.current) {
      pageTokensRef.current = [];
    }

    currentQueryRef.current = query;

    let data: GetYtSearchResultsResponse;

    if (pageIndex === 0) {
      data = (await getYtSearchResults({ searchQuery: query })).data;
    } else {
      data = (
        await getYtSearchResults({
          searchQuery: query,
          pageToken: pageTokensRef.current.at(pageIndex - 1),
        })
      ).data;
    }

    if (pageTokensRef.current.at(pageIndex) === undefined) {
      pageTokensRef.current.push(data.next_page_token);
    }

    return data.videos;
  };

  return { getResults };
}
