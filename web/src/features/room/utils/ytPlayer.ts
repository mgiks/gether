import type React from "react";
import type YouTube from "react-youtube";
import { PlayState, type YtPlayer } from "../types/player";

export function ytPlayer(ref: React.RefObject<YouTube | null>) {
  const player: YtPlayer = {
    async getPlayState() {
      const playState = (await this.getInternalPlayer()?.getPlayerState()) as number;
      switch (playState) {
        case -1:
        case 5:
          return PlayState.UNSTARTED;
        case 0:
          return PlayState.ENDED;
        case 1:
          return PlayState.PLAYING;
        case 2:
        case 3:
          return PlayState.PAUSED;
        default:
          return PlayState.UNSTARTED;
      }
    },
    async getSecondsElapsed() {
      return (await this.getInternalPlayer()?.getCurrentTime()) as number;
    },
    async playVideo() {
      this.getInternalPlayer()?.playVideo();
    },
    async pauseVideo() {
      this.getInternalPlayer()?.pauseVideo();
    },
    async seekVideoToBeginning() {
      this.getInternalPlayer()?.seekTo(0, true);
    },
    async endVideo() {
      const player = this.getInternalPlayer();
      if (!player) {
        return;
      }
      const videoDuration = await player.getDuration();
      player.seekTo(videoDuration, true);
    },
    async seekTo(secondToSeekTo) {
      this.getInternalPlayer()?.seekTo(secondToSeekTo, true);
    },
    getInternalPlayer() {
      return ref.current?.getInternalPlayer();
    },
  };

  return player;
}
