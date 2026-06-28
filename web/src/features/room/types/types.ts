import type React from "react"
import type YouTube from "react-youtube"

export type Room = {
  id: number
  owner_id: number
  max_viewers: number
  room_code: string
}

export type UserRole = "owner" | "viewer"

export type Player = {
  playerRef: React.RefObject<YouTube | null>
  playVideo: (atNseconds: number) => void
  pauseVideo: (atNseconds: number) => void
  seekVideo: (toSecond: number) => void
}

export type PlayerOnPlay = (secondsElapsed: number) => void

export type PlayerOnPause = (secondsElapsed: number) => void

export type PlayerOnSeek = (toSecond: number) => void
