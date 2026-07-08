import { useEffect, useRef, useState } from "react"
import { connectToRoom, exampleVideoId, type WsConn, type WsMsgHandlers } from "../api/ws"
import { RoomCmdPauseYtVideo, RoomCmdPlayYtVideo, RoomCmdSeekYtVideo, RoomEventUsersUpdated, RoomEventYtVideoPaused, RoomEventYtVideoPlayed, RoomEventYtVideoProgressUpdated, RoomEventYtVideoSeeked, RoomEventYtVideoSet, RoomQueryYtVideoProgress, RoomStateYtVideoProgress } from "../contracts"
import { PlayState, type Player, type PlayerOnPause, type PlayerOnPlay, type PlayerOnSeek, type PlayerState, type Room, type User, } from "../types/types"

export function useRoom(
  roomId: string,
  user: User,
  player: Player,
) {
  const wsConnRef = useRef<WsConn | null>(null)

  const [videoId, setVideoId] = useState(exampleVideoId)
  const [ownerName, setOwnerName] = useState("")
  const [viewerNames, setViewerNames] = useState<string[]>([])

  const initialPlayerState: PlayerState = {
    playState: PlayState.UNSTARTED,
    secondsElapsed: 0,
  }
  const playerState = useRef(initialPlayerState)

  const incrementSecondsElapsedIntervalIds = useRef<number[]>([])
  const incrementSecondsElapsed = () => {
    playerState.current.secondsElapsed += 1
  }

  const handlers: WsMsgHandlers = {
    async [RoomEventYtVideoSet](data) {
      setVideoId(data.video_id)
    },
    async [RoomEventYtVideoPlayed](data) {
      playerState.current.playState = PlayState.PLAYING
      playerState.current.secondsElapsed = data.seconds_elapsed

      await player.seekTo(data.seconds_elapsed)
      await player.playVideo()

      incrementSecondsElapsedIntervalIds.current.push(setInterval(incrementSecondsElapsed, 1000))
    },
    async [RoomEventYtVideoPaused](data) {
      playerState.current.playState = PlayState.PAUSED
      playerState.current.secondsElapsed = data.seconds_elapsed

      clearIntervals(incrementSecondsElapsedIntervalIds.current)

      await player.seekTo(data.seconds_elapsed)
      player.pauseVideo()
    },
    async [RoomEventYtVideoSeeked](data) {
      playerState.current.secondsElapsed = data.second_to_seek_to

      player.seekTo(data.second_to_seek_to)
    },
    async [RoomEventYtVideoProgressUpdated](data) {
      clearIntervals(incrementSecondsElapsedIntervalIds.current)
      incrementSecondsElapsedIntervalIds.current.push(setInterval(incrementSecondsElapsed, 1000))

      playerState.current.secondsElapsed = data.seconds_elapsed
    },
    async [RoomEventUsersUpdated](data) {
      setOwnerName(data.owner_id)
      setViewerNames(data.viewer_ids)
    },
    async[RoomQueryYtVideoProgress]() {
      player.getCurrentSecondsElapsed().then((secondsElapsed) => {
        wsConnRef.current?.sendJson({
          type: RoomStateYtVideoProgress,
          data: { seconds_elapsed: secondsElapsed }
        })
      })
    }
  }

  const onPlayerPlay: PlayerOnPlay = (secondsElapsed) => {
    wsConnRef.current?.sendJson({
      type: RoomCmdPlayYtVideo,
      data: { seconds_elapsed: secondsElapsed },
    })
  }

  const onPlayerPause: PlayerOnPause = (secondsElapsed) => {
    wsConnRef.current?.sendJson({
      type: RoomCmdPauseYtVideo,
      data: { seconds_elapsed: secondsElapsed },
    })
  }

  const onPlayerSeek: PlayerOnSeek = (toSecond) => {
    wsConnRef.current?.sendJson({
      type: RoomCmdSeekYtVideo,
      data: { second_to_seek_to: toSecond }
    })
  }

  useEffect(() => {
    (async function() {
      wsConnRef.current = await connectToRoom(roomId, user, handlers)
    })()

    return () => {
      wsConnRef.current?.close()
      wsConnRef.current = null
    }
  }, [user.role])

  useEffect(() => {
    if (user.role === "owner") {
      return
    }

    const syncState = async () => {
      const targetPlayerState = playerState.current
      console.log(targetPlayerState)

      if (targetPlayerState.playState !== (await player.getPlayState())) {
        switch (targetPlayerState.playState) {
          case PlayState.PLAYING:
            await player.playVideo()
            break;
          case PlayState.PAUSED:
            await player.pauseVideo()
            break;
          case PlayState.UNSTARTED:
            break;
        }
      }

      if (targetPlayerState.secondsElapsed <= 0) {
        return
      }

      const timeDiffInSeconds = Math.abs(targetPlayerState.secondsElapsed - (await player.getCurrentSecondsElapsed()))

      if (timeDiffInSeconds > 0.8) {
        player.seekTo(targetPlayerState.secondsElapsed)
      }
    }

    const intervalId = setInterval(syncState, 1000)
    return () => clearInterval(intervalId)
  }, [])

  let room: Room = {
    videoId,
    ownerName,
    viewerNames,
  }

  if (user.role === "owner") {
    room.onPlayerPlay = onPlayerPlay
    room.onPlayerPause = onPlayerPause
    room.onPlayerSeek = onPlayerSeek
  }

  return room
}

function clearIntervals(intervalIds: number[]) {
  for (const intervalId of intervalIds) {
    clearInterval(intervalId)
  }

  intervalIds.length = 0
}
