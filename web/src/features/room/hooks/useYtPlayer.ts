import { useRef } from "react";
import type { Player } from "../types/types";
import type YouTube from "react-youtube";

export function useYtPlayer() {
  const ytPlayerRef = useRef<YouTube | null>(null)
  const allowedTimeDiffInSeconds = 0.5

  const player: Player = {
    playerRef: ytPlayerRef,
    async playVideo(atNseconds) {
      const player = this.playerRef.current?.getInternalPlayer()
      const playerCurrentTime = await player.getCurrentTime() as number

      const diffInSeconds = Math.abs(playerCurrentTime - atNseconds)
      if (atNseconds > 0 && diffInSeconds > allowedTimeDiffInSeconds) {
        player.seekTo(atNseconds, true)
      }

      player.playVideo()
    },
    async pauseVideo(atNseconds) {
      const player = this.playerRef.current?.getInternalPlayer()
      const playerCurrentTime = await player.getCurrentTime() as number

      const diffInSeconds = Math.abs(playerCurrentTime - atNseconds)
      if (atNseconds > 0 && diffInSeconds > allowedTimeDiffInSeconds) {
        player.seekTo(atNseconds, true)
      }

      player.pauseVideo()
    },
    seekVideo(toSecond) {
      const player = this.playerRef.current?.getInternalPlayer()
      player.seekTo(toSecond, true)
    },
  }

  return player
}
