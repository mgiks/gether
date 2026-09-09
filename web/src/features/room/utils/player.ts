import type React from "react";
import { PlayState, type Player } from "../types/player";

export function player(ref: React.RefObject<HTMLVideoElement | null>) {
  let playState: PlayState = PlayState.UNSTARTED;

  const player: Player = {
    async getPlayState() {
      return playState;
    },
    async getSecondsElapsed() {
      return ref.current?.currentTime || -1;
    },
    async playVideo() {
      playState = PlayState.PLAYING;
      return ref.current?.play();
    },
    async pauseVideo() {
      playState = PlayState.PAUSED;
      return ref.current?.pause();
    },
    async endVideo() {
      if (!ref.current) {
        return;
      }
      playState = PlayState.ENDED;
      ref.current.currentTime = ref.current.duration;
    },
    async seekTo(secondToSeekTo) {
      if (!ref.current) {
        return;
      }
      ref.current.currentTime = secondToSeekTo;
    },
  };

  return player;
}
