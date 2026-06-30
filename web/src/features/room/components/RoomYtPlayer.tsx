import YouTube from "react-youtube"
import type { PlayerOnPause, PlayerOnPlay, PlayerOnSeek } from "../types/types"
import { useEffect, useRef } from "react"
import { debouncer } from "../utils/utils"

export type RoomYtPlayerProps = {
  ref: React.RefObject<YouTube | null>,
  videoId: string,
  onPlay?: PlayerOnPlay,
  onPause?: PlayerOnPause,
  onSeek?: PlayerOnSeek,
}

const YtPlayerStatePaused = 2

const debounceWaitInMs = 600
const debounce = debouncer(debounceWaitInMs)

function RoomYtPlayer({ ref, videoId, onPlay, onPause, onSeek }: RoomYtPlayerProps) {
  const lastTimeStampInSecondsRef = useRef(0)
  const intervalTimeoutInMs = 400
  const intervalTimeoutInSeconds = intervalTimeoutInMs / 1000
  const nonSeekTimeWindowInSeconds = 0.1

  useEffect(() => {
    if (!onSeek) {
      return
    }

    const intervalId = setInterval(
      async () => {
        if (!ref.current) {
          return
        }

        const player = await ref.current.getInternalPlayer()

        const isVideoPaused = ((await player.getPlayerState()) as number) === YtPlayerStatePaused
        if (!isVideoPaused) {
          return
        }

        const playerCurrentTimeInSeconds = (await player.getCurrentTime()) as number

        const lastTimeStampInSeconds = lastTimeStampInSecondsRef.current
        lastTimeStampInSecondsRef.current = playerCurrentTimeInSeconds

        const timeDiffInSeconds = playerCurrentTimeInSeconds - lastTimeStampInSeconds


        const seekedBack = timeDiffInSeconds < 0
        const seekedForward = timeDiffInSeconds > (intervalTimeoutInSeconds + nonSeekTimeWindowInSeconds)

        if (seekedBack || seekedForward) {
          debounce(() => onSeek(playerCurrentTimeInSeconds))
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
      onPlay={async (ev) => {
        debounce(async () => onPlay?.((await ev.target.getCurrentTime()) as number))
      }}
      onPause={async (ev) => {
        onPause?.((await ev.target.getCurrentTime()) as number)
      }}
    />
  )
}

export default RoomYtPlayer
