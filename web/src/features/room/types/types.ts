import type React from "react"
import type YouTube from "react-youtube"

export type RoomModel = {
  id: number
  owner_id: number
  max_viewers: number
  room_code: string
}

export type Room = {
  videoId: string;
  onPlayerPlay?: PlayerOnPlay;
  onPlayerPause?: PlayerOnPause;
  onPlayerSeek?: PlayerOnSeek;
}

export type UserRole = "owner" | "viewer"

export type Player = {
  playerRef: React.RefObject<YouTube | null>
  playVideo: (atNseconds: number) => Promise<void>
  pauseVideo: (atNseconds: number) => Promise<void>
  seekVideo: (toSecond: number) => Promise<void>
  adjustVideoProgress: (secondsElapsed: number) => Promise<void>
  getCurrentSecondsElapsed: () => Promise<number>
}

export type PlayerOnPlay = (secondsElapsed: number) => void

export type PlayerOnPause = (secondsElapsed: number) => void

export type PlayerOnSeek = (toSecond: number) => void
