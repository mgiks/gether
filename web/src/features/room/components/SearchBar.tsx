import { useEffect, useRef, useState } from "react";
import styles from "./SearchBar.module.scss";
import { useYtSearchSuggestions } from "../../yt/hooks/useYtSearchSuggestions";
import { useDebounce } from "../../../hooks/useDebounce";

function SearchBar() {
  const { debounce, clearDebounce } = useDebounce(200, true);

  const inputRef = useRef<HTMLInputElement>(null);
  const [typedQuery, setTypedQuery] = useState("");
  const [suggestions, setSuggestions] = useState<string[]>([]);
  const [selectedSuggestionIndex, setSelectedSuggestionIndex] = useState(-1);
  const [isInputFocused, setIsInputFocused] = useState(false);

  const controllerRef = useRef(new AbortController());
  const { getSuggestions } = useYtSearchSuggestions();

  const onInput: React.InputEventHandler<HTMLInputElement> = async (ev) => {
    const query = ev.currentTarget.value;
    setTypedQuery(query);

    if (!query) {
      setSuggestions([]);
      setSelectedSuggestionIndex(-1);
      clearDebounce();
      controllerRef.current.abort();
      controllerRef.current = new AbortController();
    }

    debounce(
      () =>
        query &&
        getSuggestions(query, controllerRef.current.signal).then(
          (suggestions) => suggestions && setSuggestions(suggestions),
        ),
    );
  };

  const onKeyDown: React.KeyboardEventHandler<HTMLInputElement> = (ev) => {
    if (ev.key === "ArrowDown" || (ev.altKey && ev.key === "j")) {
      ev.preventDefault();
      if (selectedSuggestionIndex < suggestions.length - 1) {
        setSelectedSuggestionIndex((i) => i + 1);
      } else {
        setSelectedSuggestionIndex(-1);
      }
    } else if (ev.key === "ArrowUp" || (ev.altKey && ev.key === "k")) {
      ev.preventDefault();
      if (selectedSuggestionIndex > -1) {
        setSelectedSuggestionIndex((i) => i - 1);
      } else {
        const i = suggestions.length - 1;
        setSelectedSuggestionIndex(i);
      }
    }
  };

  const onClick: React.MouseEventHandler<HTMLButtonElement> = () => {
    if (inputRef.current) {
      const input = inputRef.current;
      input.value = "";
      input.focus();
    }

    setTypedQuery("");
    setSelectedSuggestionIndex(-1);
    setSuggestions([]);
  };

  useEffect(() => {
    const input = inputRef.current!;
    if (selectedSuggestionIndex === -1) {
      input.value = typedQuery;
    } else {
      input.value = suggestions[selectedSuggestionIndex];
    }
  }, [selectedSuggestionIndex]);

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
          {inputRef.current && inputRef.current.value !== "" && (
            <button className={styles["clear-button"]} onClick={onClick}>
              <i className="fas fa-xmark"></i>
            </button>
          )}
        </div>
        <div>
          <i className="fas fa-magnifying-glass"></i>
        </div>
      </div>
      {isInputFocused && suggestions.length > 0 && (
        <ul className={styles["search-suggestions"]}>
          {suggestions.map((suggestion, i) => (
            <li
              className={
                styles["search-suggestion"] +
                (i == selectedSuggestionIndex ? " " + styles["search-suggestion--selected"] : "")
              }
              onMouseEnter={() => {
                setSelectedSuggestionIndex(i);
              }}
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
