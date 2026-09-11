import ReactPlayer from "react-player";
import { useVideoId } from "../stores/playerStore";
import styles from "./Player.module.scss";
import { usePlayerHandlers } from "../hooks/usePlayerHandlers";
import { canPlay } from "react-player/patterns";
import React, { lazy } from "react";
import type { VideoElementProps } from "react-player/types";

export type PlayerProps = {
  ref: React.RefObject<HTMLVideoElement | null>;
};

function Player({ ref }: PlayerProps) {
  const videoId = useVideoId();
  const { onPlay, onPause, onEnded, onSeeked, onBuffering } = usePlayerHandlers(ref);

  ReactPlayer.addCustomPlayer?.({
    key: "youtube",
    name: "YouTube",
    canPlay: canPlay.youtube,
    player: lazy(() => import("yt-video-element/react")) as React.LazyExoticComponent<
      React.ComponentType<VideoElementProps>
    >,
  });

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
