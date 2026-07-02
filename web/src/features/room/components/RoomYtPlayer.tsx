import YouTube from "react-youtube"
import type { PlayerOnPause, PlayerOnPlay, PlayerOnSeek } from "../types/types"
import { useRef } from "react"
import { useDebounce } from "../hooks/useDebouncer"

export type RoomYtPlayerProps = {
  ref: React.RefObject<YouTube | null>,
  videoId: string,
  onPlay?: PlayerOnPlay,
  onPause?: PlayerOnPause,
  onSeek?: PlayerOnSeek,
}

function RoomYtPlayer({ ref, videoId, onPlay, onPause, onSeek }: RoomYtPlayerProps) {
  const seekIntervalId = useRef(-1)
  const lastTimeStampInSecondsRef = useRef(0)
  const debounce = useDebounce(1000)

  const checkSeeked = async () => {
    if (!ref.current) {
      return
    }

    const playerCurrentTimeInSeconds = (await ref.current.getInternalPlayer().getCurrentTime()) as number
    const lastTimeStampInSeconds = lastTimeStampInSecondsRef.current

    if (playerCurrentTimeInSeconds !== lastTimeStampInSeconds) {
      debounce(() => onSeek?.(playerCurrentTimeInSeconds))
      lastTimeStampInSecondsRef.current = playerCurrentTimeInSeconds
    }
  }

  return (
    <YouTube
      ref={ref}
      videoId={videoId}
      onStateChange={(ev) => {
        clearInterval(seekIntervalId.current)

        if (onSeek !== undefined && ev.data === 2) {
          lastTimeStampInSecondsRef.current = (ev.target.getCurrentTime()) as number
          seekIntervalId.current = setInterval(checkSeeked, 400)
        }
      }}
      onPlay={async (ev) => {
        onPlay?.((await ev.target.getCurrentTime()) as number)
      }}
      onPause={async (ev) => {
        onPause?.((await ev.target.getCurrentTime()) as number)
      }}
    />
  )
}

export default RoomYtPlayer
