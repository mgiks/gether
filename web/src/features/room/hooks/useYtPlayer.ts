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
      const playerCurrentTimeInSeconds = (await player.getCurrentTime()) as number

      const diffInSeconds = Math.abs(playerCurrentTimeInSeconds - atNseconds)
      if (diffInSeconds > allowedTimeDiffInSeconds) {
        await player.seekTo(atNseconds, true)
      }

      await player.playVideo()
    },
    async pauseVideo(atNseconds) {
      const player = this.playerRef.current?.getInternalPlayer()
      const playerCurrentTimeInSeconds = (await player.getCurrentTime()) as number

      const diffInSeconds = Math.abs(playerCurrentTimeInSeconds - atNseconds)
      if (diffInSeconds > allowedTimeDiffInSeconds) {
        await player.seekTo(atNseconds, true)
      }

      await player.pauseVideo()
    },
    async seekVideo(toSecond) {
      const player = this.playerRef.current?.getInternalPlayer()
      await player.seekTo(toSecond, true)
    },
  }

  return player
}
