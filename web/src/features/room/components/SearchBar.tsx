import { useRef, useState } from "react";
import styles from "./SearchBar.module.scss";
import { useYtSearchSuggestions } from "../../yt/hooks/useYtSearchSuggestions";
import { useDebounce } from "../../../hooks/useDebounce";

function SearchBar() {
  const { getSuggestions } = useYtSearchSuggestions();
  const debounce = useDebounce(150, true);

  const inputRef = useRef<HTMLInputElement>(null);
  const [query, setQuery] = useState("");
  const [suggestions, setSuggestions] = useState<string[]>([]);

  const onInput = async (ev: React.InputEvent<HTMLInputElement>) => {
    const query = ev.currentTarget.value;
    setQuery(query);
    debounce(() => getSuggestions(query).then((suggestions) => setSuggestions(suggestions)));
  };

  const onClick = () => {
    setQuery("");

    const input = inputRef.current;
    if (input) {
      input.value = "";
      input.focus();
    }
  };

  return (
    <search>
      <div className={styles["search-bar"]}>
        <input
          className={styles["search-bar__input"]}
          placeholder="Search"
          ref={inputRef}
          onInput={onInput}
        ></input>
        <div className={styles["search-bar__controls"]}>
          {query.length > 0 && (
            <button className={styles["clear-button"]} onClick={onClick}>
              <i className="fas fa-xmark"></i>
            </button>
          )}
        </div>
        <div>
          <i className="fas fa-magnifying-glass"></i>
        </div>
      </div>
      {suggestions && suggestions.length > 0 && (
        <ul className={styles["search-suggestions"]}>
          {suggestions.map((suggestion) => (
            <li>
              {new DOMParser().parseFromString(suggestion, "text/html").documentElement.textContent}
            </li>
          ))}
        </ul>
      )}
    </search>
  );
}

export default SearchBar;
