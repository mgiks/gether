import { useRef, useState } from "react";
import styles from "./SearchBar.module.scss";

function SearchBar() {
  const inputRef = useRef<HTMLInputElement>(null);
  const [query, setQuery] = useState("");

  const onInput = (ev: React.InputEvent<HTMLInputElement>) => {
    setQuery(ev.currentTarget.value);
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
    <div className={styles["search-bar-container"]}>
      <input
        className={styles["search-bar"]}
        placeholder="Search"
        ref={inputRef}
        onInput={onInput}
      ></input>
      {query.length > 0 && (
        <button className={styles["clear-button"]} onClick={onClick}>
          <i className="fas fa-xmark"></i>
        </button>
      )}
      <div>
        <i className="fas fa-magnifying-glass"></i>
      </div>
    </div>
  );
}

export default SearchBar;
