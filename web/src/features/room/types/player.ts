import type YouTube from "react-youtube"

export interface Player {
  playVideo: () => Promise<void>
  pauseVideo: () => Promise<void>
  stopVideo: () => Promise<void>
  seekTo: (toSecond: number) => Promise<void>
  getCurrentSecondsElapsed: () => Promise<number>
  getPlayState: () => Promise<PlayState>
  getPlayStateString: () => Promise<"unstarted" | "playing" | "paused" | "ended">
}

export interface YtPlayer extends Player {
  playerRef: React.RefObject<YouTube | null>
}

export type PlayState = (typeof PlayState)[keyof typeof PlayState]

export const PlayState = {
  UNSTARTED: -1,
  ENDED: 0,
  PLAYING: 1,
  PAUSED: 2,
} as const
