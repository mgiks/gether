import { useRef } from "react";
import type YouTube from "react-youtube";
import { PlayState, type YtPlayer } from "../types/player";

export function useYtPlayer() {
  const ytPlayerRef = useRef<YouTube | null>(null);

  const player: YtPlayer = {
    playerRef: ytPlayerRef,
    async playVideo() {
      return this.playerRef.current?.getInternalPlayer().playVideo();
    },
    async pauseVideo() {
      return this.playerRef.current?.getInternalPlayer().pauseVideo();
    },
    async stopVideo() {
      return this.playerRef.current?.getInternalPlayer().stopVideo();
    },
    async seekTo(toSecond) {
      return this.playerRef.current?.getInternalPlayer().seekTo(toSecond, true);
    },
    async getCurrentSecondsElapsed() {
      return this.playerRef.current?.getInternalPlayer().getCurrentTime() as number;
    },
    async getPlayState() {
      return this.playerRef.current?.getInternalPlayer().getPlayerState() as PlayState;
    },
    async getPlayStateString() {
      const playState = await this.getPlayState();
      switch (playState) {
        case PlayState.PLAYING:
          return "playing";
        case PlayState.PAUSED:
          return "paused";
        case PlayState.ENDED:
          return "ended";
        case PlayState.UNSTARTED:
          return "unstarted";
        default:
          return "unstarted";
      }
    },
  };

  return { player };
}
