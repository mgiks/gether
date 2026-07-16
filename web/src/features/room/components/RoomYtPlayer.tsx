import YouTube from "react-youtube"
import React, { useRef } from "react"
import { useDebounce } from "../hooks/useDebouncer"
import { RoomCmdEndYtVideo, RoomCmdPauseYtVideo, RoomCmdPlayYtVideo, RoomCmdSeekYtVideo } from "../types/contracts.ts"
import type { WsConn } from "../types/ws.ts"

export type RoomYtPlayerProps = {
  ref: React.RefObject<YouTube | null>,
  shown: boolean,
  videoId: string,
  wsConnRef: React.RefObject<WsConn | null>
}

function RoomYtPlayer({ ref, shown, videoId, wsConnRef }: RoomYtPlayerProps) {
  const seekIntervalId = useRef(-1)
  const lastTimeStampInSecondsRef = useRef(0)
  const debounce = useDebounce(1000)

  const onPlay = (secondsElapsed: number) => {
    wsConnRef.current?.sendJson({
      type: RoomCmdPlayYtVideo,
      data: { seconds_elapsed: secondsElapsed },
    })
  }

  const onPause = (secondsElapsed: number) => {
    wsConnRef.current?.sendJson({
      type: RoomCmdPauseYtVideo,
      data: { seconds_elapsed: secondsElapsed },
    })
  }

  const onEnd = (secondsElapsed: number) => {
    wsConnRef.current?.sendJson({
      type: RoomCmdEndYtVideo,
      data: { seconds_elapsed: secondsElapsed }
    })
  }

  const onSeek = (toSecond: number) => {
    wsConnRef.current?.sendJson({
      type: RoomCmdSeekYtVideo,
      data: { second_to_seek_to: toSecond }
    })
  }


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

  if (!shown) {
    return null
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
        onPlay((await ev.target.getCurrentTime()) as number)
      }}
      onPause={async (ev) => {
        onPause((await ev.target.getCurrentTime()) as number)
      }}
      onEnd={async (ev) => {
        onEnd((await ev.target.getCurrentTime()) as number)
      }}
    />
  )
}

export default RoomYtPlayer
