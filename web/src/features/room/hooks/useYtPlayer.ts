import { useRef } from "react";
import type { Player, PlayState } from "../types/types";
import type YouTube from "react-youtube";

export function useYtPlayer() {
  const ytPlayerRef = useRef<YouTube | null>(null)

  const player: Player = {
    playerRef: ytPlayerRef,
    async playVideo() {
      return this.playerRef.current?.getInternalPlayer().playVideo()
    },
    async pauseVideo() {
      return this.playerRef.current?.getInternalPlayer().pauseVideo()
    },
    async seekTo(toSecond) {
      return this.playerRef.current?.getInternalPlayer().seekTo(toSecond, true)
    },
    async getCurrentSecondsElapsed() {
      return this.playerRef.current?.getInternalPlayer().getCurrentTime() as number
    },
    async getPlayState() {
      return this.playerRef.current?.getInternalPlayer().getPlayerState() as PlayState
    },
  }

  return player
}
