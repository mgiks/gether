import type React from "react";
import { type Player } from "../types/player";
import type { VideoElement } from "../types/videoElement";

export function usePlayer(ref: React.RefObject<VideoElement>) {
  const player: Player = {
    async getPlayState() {
      return ref.current.playState;
    },
    async getSecondsElapsed() {
      return ref.current.currentTime;
    },
    async playVideo() {
      ref.current.play();
    },
    async pauseVideo() {
      ref.current.pause();
    },
    async endVideo() {
      ref.current.currentTime = ref.current.duration;
    },
    async seekTo(secondToSeekTo) {
      ref.current.currentTime = secondToSeekTo;
    },
  };

  return { player };
}
