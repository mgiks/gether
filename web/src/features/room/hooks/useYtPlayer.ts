import { useRef } from "react";
import type { Player } from "../types/types";
import type YouTube from "react-youtube";

export function useYtPlayer() {
  const ytPlayerRef = useRef<YouTube | null>(null)

  const player: Player = {
    playerRef: ytPlayerRef,
    playVideo(atNseconds) {
      const player = this.playerRef.current?.getInternalPlayer()
      if (atNseconds > 0) {
        player.seekTo(atNseconds, true)
      }
      player.playVideo()
    },
    pauseVideo(atNseconds) {
      const player = this.playerRef.current?.getInternalPlayer()
      player.seekTo(atNseconds, true)
      player.pauseVideo()
    },
  }

  return player
}
