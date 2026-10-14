import { useEffect, useRef, useState } from "react";
import { useYtSearchResults } from "../hooks/useYtSearchResults";
import type { VideoWithPageToken } from "../types/api";
import styles from "./YtSearchResults.module.scss";
import { usePlayerActions } from "../../room/hooks/usePlayerActions";

export type YtSearchResultsProps = {
  searchQuery: string;
  resultsOpened: boolean;
  setResultsOpened: (v: boolean) => void;
};

function YtSearchResults({ searchQuery, resultsOpened, setResultsOpened }: YtSearchResultsProps) {
  const [results, setResults] = useState<VideoWithPageToken[]>([]);
  const [showLoadSpinner, setShowLoadSpinner] = useState(true);

  const reachedBottomLockedRef = useRef(false);
  const nextResultFuncRef = useRef<() => Promise<VideoWithPageToken[]>>(async () => []);

  const { getResultsForQuery } = useYtSearchResults();

  useEffect(() => {
    if (!searchQuery) {
      return;
    }

    setResults([]);
    setShowLoadSpinner(true);

    const { nextResults } = getResultsForQuery(searchQuery);
    nextResultFuncRef.current = nextResults;

    nextResultFuncRef.current().then((newRes) => setResults(newRes));
  }, [searchQuery]);

  const onScroll: React.UIEventHandler<HTMLDivElement> = (ev) => {
    const elem = ev.currentTarget;
    const reachedBottom = elem.scrollTop === elem.scrollHeight - elem.offsetHeight;

    if (reachedBottom && !reachedBottomLockedRef.current) {
      reachedBottomLockedRef.current = true;

      nextResultFuncRef
        .current()
        .then((newRes) => {
          if (newRes.length === 0) {
            setShowLoadSpinner(false);
          }
          setResults((oldRes) => oldRes.concat(newRes));
        })
        .then(() => (reachedBottomLockedRef.current = false));
    }
  };

  const onClick = (videoId: string) => {
    setVideo(videoId);
    setResultsOpened(false);
  };

  const { setVideo } = usePlayerActions();

  return (
    searchQuery &&
    results.length > 0 &&
    resultsOpened && (
      <>
        <div className={styles["results-section"]}>
          <div className={styles["close-button-section"]}>
            <button className={styles["close-button"]} onClick={() => setResultsOpened(false)}>
              <i className="fas fa-xmark"></i>
            </button>
          </div>
          <div className={styles["results-wrapper"]} onScroll={onScroll}>
            <ol className={styles.results}>
              {results.map((res) => (
                <li key={res.videoId + res.pageToken}>
                  <article
                    onClick={() => {
                      onClick(res.videoId);
                    }}
                    className={styles.result}
                  >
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
            {showLoadSpinner && (
              <div className={styles["load-spinner-wrapper"]}>
                <div className={styles["load-spinner"]} />
              </div>
            )}
          </div>
        </div>
      </>
    )
  );
}

export default YtSearchResults;
