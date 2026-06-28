import YouTube from "react-youtube"
import type { PlayerOnPause, PlayerOnPlay, PlayerOnSeek } from "../types/types"
import { useEffect, useRef } from "react"

export type RoomYtPlayerProps = {
  ref: React.RefObject<YouTube | null>,
  videoId: string,
  onPlay: PlayerOnPlay,
  onPause: PlayerOnPause,
  onSeek: PlayerOnSeek,
}

function RoomYtPlayer({ ref, videoId, onPlay, onPause, onSeek }: RoomYtPlayerProps) {
  const lastTimeStampInSecondsRef = useRef(0)
  const intervalTimeoutInMs = 500
  const intervalTimeoutInSeconds = intervalTimeoutInMs / 1000
  const nonSeekTimeWindowInSeconds = 0.1

  useEffect(() => {
    const intervalId = setInterval(
      async () => {
        if (!ref.current) {
          return
        }

        const player = await ref.current.getInternalPlayer()
        const playerCurrentTime = (await player.getCurrentTime()) as number

        const lastTimeStampInSeconds = lastTimeStampInSecondsRef.current
        lastTimeStampInSecondsRef.current = playerCurrentTime

        const timeDiffInSeconds = playerCurrentTime - lastTimeStampInSeconds

        if (timeDiffInSeconds < 0 || timeDiffInSeconds > (intervalTimeoutInSeconds + nonSeekTimeWindowInSeconds)) {
          onSeek(playerCurrentTime)
        }
      },
      intervalTimeoutInMs
    )
    return () => clearInterval(intervalId)
  }, [])

  return (
    <YouTube
      ref={ref}
      videoId={videoId}
      onPlay={(ev) => {
        onPlay(ev.target.getCurrentTime() as number)
      }}
      onPause={(ev) => {
        onPause(ev.target.getCurrentTime() as number)
      }}
    />
  )
}

export default RoomYtPlayer
