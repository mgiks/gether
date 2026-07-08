import type React from "react"
import type YouTube from "react-youtube"

export type RoomModel = {
  id: number
  owner_id: string
  max_viewers: number
  room_code: string
}

export type Room = {
  videoId: string
  ownerName: string
  viewerNames: string[]
  onPlayerPlay?: PlayerOnPlay
  onPlayerPause?: PlayerOnPause
  onPlayerSeek?: PlayerOnSeek
}

export type User = {
  name: string
  role: UserRole
}

export type UserRole = "owner" | "viewer"

export type Player = {
  playerRef: React.RefObject<YouTube | null>
  playVideo: () => Promise<void>
  pauseVideo: () => Promise<void>
  seekTo: (toSecond: number) => Promise<void>
  getCurrentSecondsElapsed: () => Promise<number>
  getPlayState: () => Promise<PlayState>
}

export type PlayerOnPlay = (secondsElapsed: number) => void

export type PlayerOnPause = (secondsElapsed: number) => void

export type PlayerOnSeek = (toSecond: number) => void

export const PlayState = {
  UNSTARTED: -1,
  ENDED: 0,
  PLAYING: 1,
  PAUSED: 2,
} as const

export type PlayState = (typeof PlayState)[keyof typeof PlayState]

export type PlayerState = {
  playState: PlayState
  secondsElapsed: number
}
