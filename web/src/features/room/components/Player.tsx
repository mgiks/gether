import ReactPlayer from "react-player";
import { useVideoId } from "../stores/playerStore";
import styles from "./Player.module.scss";
import { usePlayerHandlers } from "../hooks/usePlayerHandlers";
import { canPlay } from "react-player/patterns";
import React, { lazy, useEffect } from "react";
import type { VideoElementProps } from "react-player/types";
import type { VideoElement } from "../types/videoElement";
import { PlayState } from "../types/player";

export type PlayerProps = {
  ref: React.RefObject<VideoElement | null>;
};

function Player({ ref }: PlayerProps) {
  const videoId = useVideoId();
  const pRef = ref as React.RefObject<VideoElement>;
  const { onPlay, onPause, onEnded, onSeeked, onBuffering } = usePlayerHandlers(pRef);

  ReactPlayer.addCustomPlayer?.({
    key: "youtube",
    name: "YouTube",
    canPlay: canPlay.youtube,
    player: lazy(() => import("yt-video-element/react")) as React.LazyExoticComponent<
      React.ComponentType<VideoElementProps>
    >,
  });

  useEffect(() => {
    if (!pRef.current) {
      return;
    }
    pRef.current.playState = PlayState.UNSTARTED;
  }, [videoId]);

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
