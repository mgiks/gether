import styles from "./YtSearchResultsToggleButton.module.scss";

export type YtSearchResultsToggleButtonProps = {
  setResultsOpened: React.Dispatch<React.SetStateAction<boolean>>;
};

function YtSearchResultsToggleButton({ setResultsOpened }: YtSearchResultsToggleButtonProps) {
  return (
    <button className={styles["button"]} onClick={() => setResultsOpened((prev) => !prev)}>
      <i className="fas fa-list"></i>
    </button>
  );
}

export default YtSearchResultsToggleButton;
