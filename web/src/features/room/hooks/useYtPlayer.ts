import { useRef } from "react";
import type { Player } from "../types/types";
import type YouTube from "react-youtube";

export function useYtPlayer() {
  const ytPlayerRef = useRef<YouTube | null>(null)
  const allowedTimeDiffInSeconds = 0.5

  const player: Player = {
    playerRef: ytPlayerRef,
    async playVideo(atNseconds) {
      await this.adjustVideoProgress(atNseconds)

      const player = this.playerRef.current?.getInternalPlayer()
      await player.playVideo()
    },
    async pauseVideo(atNseconds) {
      await this.adjustVideoProgress(atNseconds)

      const player = this.playerRef.current?.getInternalPlayer()
      await player.pauseVideo()
    },
    async seekVideo(toSecond) {
      const player = this.playerRef.current?.getInternalPlayer()
      await player.seekTo(toSecond, true)
    },
    async adjustVideoProgress(secondsElapsed) {
      const player = this.playerRef.current?.getInternalPlayer()
      const playerCurrentTimeInSeconds = (await player.getCurrentTime()) as number

      const diffInSeconds = Math.abs(playerCurrentTimeInSeconds - secondsElapsed)
      if (diffInSeconds > allowedTimeDiffInSeconds) {
        await player.seekTo(secondsElapsed, true)
      }
    },
    async getCurrentSecondsElapsed() {
      return this.playerRef.current?.getInternalPlayer().getCurrentTime() as number
    }
  }

  return player
}
