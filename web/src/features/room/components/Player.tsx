import ReactPlayer from "react-player";
import { useVideoId } from "../stores/playerStore";
import styles from "./Player.module.scss";
import { usePlayerHandlers } from "../hooks/usePlayerHandlers";

export type PlayerProps = {
  ref: React.RefObject<HTMLVideoElement | null>;
};

function Player({ ref }: PlayerProps) {
  const videoId = useVideoId();
  const { onPlay, onPause, onEnded, onSeeked, onBuffering } = usePlayerHandlers(ref);

  return (
    <ReactPlayer
      ref={ref}
      style={{ width: "100%", height: "auto", aspectRatio: "16/9" }}
      className={styles["player"]}
      src={"https://www.youtube.com/watch?v=" + videoId}
      controls={true}
      onPlay={onPlay}
      onWaiting={onBuffering}
      onPause={onPause}
      onEnded={onEnded}
      onSeeked={onSeeked}
    />
  );
}

export default Player;
