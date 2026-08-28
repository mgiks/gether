import { useEffect, useRef, useState } from "react";
import { useYtSearchResults } from "../hooks/useYtSearchResults";
import type { Video } from "../types/api";
import styles from "./YtSearchResults.module.scss";

export type YtSearchResultsProps = {
  searchQuery: string;
};

function YtSearchResults({ searchQuery }: YtSearchResultsProps) {
  const [pageIndex] = useState(0);
  const [results, setResults] = useState<Video[]>([]);

  const prevSearchQuery = useRef("");

  const { getResults } = useYtSearchResults();

  useEffect(() => {
    if (!searchQuery || searchQuery == prevSearchQuery.current) {
      return;
    }

    getResults(searchQuery, pageIndex)
      .then((newRes) => {
        setResults((res) =>
          searchQuery === prevSearchQuery.current ? res.concat(newRes) : newRes,
        );
      })
      .then(() => {
        prevSearchQuery.current = searchQuery;
      });
  }, [searchQuery, pageIndex]);

  return (
    searchQuery &&
    results.length > 0 && (
      <div className={styles.results}>
        <ol>
          {results.map((res) => (
            <li key={res.thumbnail.url}>{res.title}</li>
          ))}
        </ol>
      </div>
    )
  );
}

export default YtSearchResults;
