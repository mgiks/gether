import { useRef } from "react";
import type { Player } from "../types/types";
import type YouTube from "react-youtube";

export function useYtPlayer() {
  const ytPlayerRef = useRef<YouTube | null>(null)

  const player: Player = {
    playerRef: ytPlayerRef,
    playVideo() {
      this.playerRef.current?.getInternalPlayer().playVideo()
    },
    pauseVideo(atNseconds) {
      const player = this.playerRef.current?.getInternalPlayer()
      player.seekTo(atNseconds, false)
      player.pauseVideo()
    },
  }

  return player
}
