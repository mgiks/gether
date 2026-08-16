import { useEffect, useRef, useState } from "react";
import styles from "./SearchBar.module.scss";
import { useYtSearchSuggestions } from "../../yt/hooks/useYtSearchSuggestions";
import { useDebounce } from "../../../hooks/useDebounce";

function SearchBar() {
  const debounce = useDebounce(200, true);
  const inputRef = useRef<HTMLInputElement>(null);
  const { getSuggestions } = useYtSearchSuggestions();
  const [typedQuery, setTypedQuery] = useState("");
  const [query, setQuery] = useState("");
  const [suggestions, setSuggestions] = useState<string[]>([]);
  const [selectedSuggestionIndex, setSelectedSuggestionIndex] = useState(-1);
  const [isInputFocused, setIsInputFocused] = useState(false);

  const onInput: React.InputEventHandler<HTMLInputElement> = async (ev) => {
    const query = ev.currentTarget.value;
    setQuery(query);
    setTypedQuery(query);
    debounce(() =>
      getSuggestions(query)
        .then((suggestions) => {
          if (suggestions) {
            return suggestions.map(
              (suggestion) =>
                new DOMParser().parseFromString(suggestion, "text/html").documentElement
                  .textContent,
            );
          } else {
            return [];
          }
        })
        .then((suggestions) => setSuggestions(suggestions)),
    );
  };

  const onKeyDown: React.KeyboardEventHandler<HTMLInputElement> = (ev) => {
    if (ev.key === "ArrowDown") {
      ev.preventDefault();
      if (selectedSuggestionIndex < suggestions.length - 1) {
        setSelectedSuggestionIndex((i) => i + 1);
        setQuery(suggestions[selectedSuggestionIndex + 1]);
      } else {
        setQuery(typedQuery);
        setSelectedSuggestionIndex(-1);
      }
    } else if (ev.key === "ArrowUp") {
      ev.preventDefault();
      if (selectedSuggestionIndex > -1) {
        setSelectedSuggestionIndex((i) => i - 1);
        if (selectedSuggestionIndex - 1 === -1) {
          setQuery(typedQuery);
        } else {
          setQuery(suggestions[selectedSuggestionIndex - 1]);
        }
      } else {
        const i = suggestions.length - 1;
        setSelectedSuggestionIndex(i);
        setQuery(suggestions[i]);
      }
    }
  };

  const onClick: React.MouseEventHandler<HTMLButtonElement> = () => {
    setQuery("");
    setSelectedSuggestionIndex(-1);
    setSuggestions([]);
    inputRef.current?.focus();
  };

  useEffect(() => {
    inputRef.current!.value = query;
    if (query === "") {
      setSelectedSuggestionIndex(-1);
    }
  }, [query]);

  return (
    <search>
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
          {query && query.length > 0 && (
            <button className={styles["clear-button"]} onClick={onClick}>
              <i className="fas fa-xmark"></i>
            </button>
          )}
        </div>
        <div>
          <i className="fas fa-magnifying-glass"></i>
        </div>
      </div>
      {isInputFocused && suggestions && suggestions.length > 0 && (
        <ul className={styles["search-suggestions"]}>
          {suggestions.map((suggestion, i) => (
            <li
              className={
                "search-suggestion " +
                (i == selectedSuggestionIndex && styles["search-suggestion--selected"])
              }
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
