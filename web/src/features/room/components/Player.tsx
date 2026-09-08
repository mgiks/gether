import ReactPlayer from "react-player";
import { useVideoId } from "../stores/playerStore";
import styles from "./Player.module.scss";

function Player() {
  const videoId = useVideoId();
  return (
    <ReactPlayer
      width="100%"
      height="100%"
      className={styles["player"]}
      src={"https://www.youtube.com/watch?v=" + videoId}
      controls={true}
    />
  );
}

export default Player;
