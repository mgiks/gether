import { useEffect, useRef, useState } from "react";
import { useYtSearchResults } from "../hooks/useYtSearchResults";
import type { Video } from "../types/api";
import styles from "./YtSearchResults.module.scss";

export type YtSearchResultsProps = {
  searchQuery: string;
};

function YtSearchResults({ searchQuery }: YtSearchResultsProps) {
  const [pageIndex, setPageIndex] = useState(0);
  const [results, setResults] = useState<Video[]>([]);

  const prevSearchQuery = useRef("");

  const { getResults } = useYtSearchResults();

  useEffect(() => {
    if (!searchQuery) {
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

  const onScroll: React.UIEventHandler<HTMLDivElement> = (ev) => {
    const elem = ev.currentTarget;
    const reachedBottom = elem.scrollTop === elem.scrollHeight - elem.offsetHeight;

    if (reachedBottom) {
      setPageIndex((prevVal) => prevVal + 1);
    }
  };

  return (
    searchQuery &&
    results.length > 0 && (
      <div className={styles["results-section"]}>
        <div className={styles["results-wrapper"]} onScroll={onScroll}>
          <ol className={styles.results}>
            {results.map((res) => (
              <li key={res.thumbnail.url}>
                <article className={styles.result}>
                  <div className={styles["result__image-wrapper"]}>
                    <img
                      width={160}
                      height={90}
                      src={res.thumbnail.url}
                      className={styles.result__image}
                    />
                    <div className={styles.result__duration}>{res.length}</div>
                  </div>
                  <div className={styles["result__text-wrapper"]}>
                    <p className={styles["result__title"]}>{res.title}</p>
                    <p className={styles["result__views-and-published"]}>
                      {res.viewCount} {"•"} {res.published}
                    </p>
                  </div>
                </article>
              </li>
            ))}
          </ol>
        </div>
      </div>
    )
  );
}

export default YtSearchResults;
