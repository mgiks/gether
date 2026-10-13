import { useEffect, useRef, useState } from "react";
import styles from "./SearchBar.module.scss";
import { useYtSearchSuggestions } from "../../yt/hooks/useYtSearchSuggestions";
import { useDebounce } from "../../../hooks/useDebounce";

export type SearchBarProps = {
  setSearchQuery: (val: string) => void;
  setResultsOpened: (val: boolean) => void;
};

function SearchBar({ setSearchQuery, setResultsOpened }: SearchBarProps) {
  const [typedQuery, setTypedQuery] = useState("");
  const [suggestions, setSuggestions] = useState<string[]>([]);
  const [selectedSuggestionIndex, setSelectedSuggestionIndex] = useState(-1);
  const [isInputFocused, setIsInputFocused] = useState(false);

  const inputRef = useRef<HTMLInputElement>(null);
  const controllerRef = useRef(new AbortController());

  const { debounce } = useDebounce(200, true);
  const { getSuggestions } = useYtSearchSuggestions();

  const onInput: React.InputEventHandler<HTMLInputElement> = async (ev) => {
    const query = ev.currentTarget.value;
    setTypedQuery(query);

    if (!query) {
      setSuggestions([]);
      setSelectedSuggestionIndex(-1);
      controllerRef.current.abort();
      controllerRef.current = new AbortController();
      return;
    }

    debounce(() =>
      getSuggestions(query, controllerRef.current.signal).then((suggestions) =>
        setSuggestions(suggestions),
      ),
    );
  };

  const onKeyDown: React.KeyboardEventHandler<HTMLInputElement> = (ev) => {
    const isNext = ev.key === "ArrowDown" || (ev.altKey && ev.key === "j");
    const isPrev = ev.key === "ArrowUp" || (ev.altKey && ev.key === "k");
    const isSearch = ev.key === "Enter";

    if (isNext || isPrev) {
      ev.preventDefault();
      setSelectedSuggestionIndex((i) => {
        if (isNext) {
          return selectedSuggestionIndex < suggestions.length - 1 ? i + 1 : -1;
        }
        return selectedSuggestionIndex > -1 ? i - 1 : suggestions.length - 1;
      });
      return;
    }

    if (isSearch) {
      search();
    }
  };

  const onClick: React.MouseEventHandler<HTMLButtonElement> = () => {
    const input = inputRef.current;
    if (input) {
      input.value = "";
      input.focus();
    }

    setTypedQuery("");
    setSelectedSuggestionIndex(-1);
    setSuggestions([]);
  };

  const search = () => {
    const input = inputRef.current;
    if (input) {
      input.blur();
      setSearchQuery(input.value);
      setResultsOpened(true);
    }
  };

  useEffect(() => {
    const input = inputRef.current!;
    input.value =
      selectedSuggestionIndex === -1 ? typedQuery : suggestions[selectedSuggestionIndex];
  }, [selectedSuggestionIndex]);

  return (
    <search className={styles["search-bar-wrapper"]}>
      <div className={styles["search-bar"]}>
        <input
          className={styles["search-bar__input"]}
          placeholder="Search"
          ref={inputRef}
          onInput={onInput}
          onKeyDown={onKeyDown}
          onFocus={() => setIsInputFocused(true)}
          onBlur={() => setIsInputFocused(false)}
        ></input>
        <div className={styles["search-bar__controls"]}>
          {inputRef.current && inputRef.current.value !== "" && (
            <button className={styles["clear-button"]} onClick={onClick}>
              <i className="fas fa-xmark"></i>
            </button>
          )}
        </div>
        <div className={styles["search-icon"]}>
          <button className={styles["search-button"]} onClick={search}>
            <i className="fas fa-magnifying-glass"></i>
          </button>
        </div>
      </div>
      {isInputFocused && suggestions.length > 0 && (
        <ul className={styles["search-suggestions"]}>
          {suggestions.map((suggestion, i) => (
            <li
              key={suggestion}
              className={
                styles["search-suggestion"] +
                " " +
                (i == selectedSuggestionIndex ? +styles["search-suggestion--selected"] : "")
              }
              onMouseEnter={() => {
                setSelectedSuggestionIndex(i);
              }}
              onPointerDown={search}
            >
              {suggestion}
            </li>
          ))}
        </ul>
      )}
    </search>
  );
}

export default SearchBar;
