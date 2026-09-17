import type React from "react";
import { PlayState, type Player } from "../types/player";
import type { VideoElement } from "../types/videoElement";

export function usePlayer(ref: React.RefObject<VideoElement | null>) {
  const player: Player = {
    async getPlayState() {
      return ref.current?.playState || PlayState.UNSTARTED;
    },
    async getSecondsElapsed() {
      return ref.current?.currentTime || 0;
    },
    async playVideo() {
      return ref.current?.play();
    },
    async pauseVideo() {
      return ref.current?.pause();
    },
    async endVideo() {
      if (!ref.current) {
        return;
      }
      ref.current.currentTime = ref.current.duration;
    },
    async seekTo(secondToSeekTo) {
      if (!ref.current) {
        return;
      }
      ref.current.currentTime = secondToSeekTo;
    },
  };

  return { player };
}
