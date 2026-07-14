import type React from "react"
import { BACKEND_WS_URL } from "../../../consts"
import {
  RoomEventYtVideoSet, RoomEventYtVideoPaused, RoomEventYtVideoSeeked, RoomCmdSetYtVideo,
  type RoomIncoming, RoomEventYtVideoPlayed, RoomEventUsersUpdated, RoomQueryYtVideoProgress
} from "../types/contracts"
import type { WsConn, WsMsgHandlers, WsMsgIncoming, WsMsgOutgoing } from "../types/ws"
import { exampleVideoId, type RoomStateAction } from "../reducers/roomStateReducer"
import type { Player } from "../types/player"

const ROOMS_WS_ENDPOINT = "/rooms/"

export function connectToRoomWs(
  roomId: string,
  userName: string,
  accessToken: string,
  wsMsgHandlers: WsMsgHandlers
) {
  const conn = new WebSocket(`${BACKEND_WS_URL}${ROOMS_WS_ENDPOINT}${roomId}?user_name=${userName}&access_token=${accessToken}`)

  const wsConn: WsConn = {
    conn: conn,
    sendJson(data) {
      const msg = JSON.stringify(data)
      this.conn.send(msg)
    },
    close() {
      this.conn.close()
    }
  }

  wsConn.conn.addEventListener("open", () => {
    const msg: WsMsgOutgoing = {
      type: RoomCmdSetYtVideo,
      data: {
        video_id: exampleVideoId,
      }
    }
    wsConn.sendJson(msg)
  })

  const handleMsg = async <K extends keyof RoomIncoming>(
    handlers: Partial<WsMsgHandlers>,
    msg: { type: K, data: RoomIncoming[K] }
  ) => {
    handlers[msg.type]?.(msg.data)
  }

  conn.addEventListener("message", async (ev) => {
    const payload = JSON.parse(ev.data) as WsMsgIncoming
    console.log(payload)

    handleMsg(wsMsgHandlers, payload)
  })

  return { wsConn: wsConn, connReadyState: conn.readyState }
}

export function createWsHandlers(
  dispatch: React.Dispatch<RoomStateAction>,
  player: Pick<Player, "getCurrentSecondsElapsed">,
  wsConnRef: React.RefObject<WsConn | null>,
) {
  const handlers: WsMsgHandlers = {
    [RoomEventYtVideoSet](data) {
      dispatch({
        type: "VIDEO_SET",
        videoId: data.video_id,
      })
    },
    [RoomEventYtVideoPlayed](data) {
      dispatch({
        type: "VIDEO_PLAYED",
        secondsElapsed: data.seconds_elapsed,
      })
    },
    [RoomEventYtVideoPaused](data) {
      dispatch({
        type: "VIDEO_PAUSED",
        secondsElapsed: data.seconds_elapsed,
      })
    },
    [RoomEventYtVideoSeeked](data) {
      dispatch({
        type: "VIDEO_SEEKED",
        secondToSeekTo: data.second_to_seek_to
      })
    },
    // [RoomEventYtVideoProgressUpdated](data) {
    //   dispatch({
    //     type: "VIDEO_SEEKED",
    //     secondToSeekTo: data.seconds_elapsed,
    //   })
    // },
    [RoomEventUsersUpdated](data) {
      dispatch({
        type: "USERS_UPDATED",
        users: data.users,
      })
    },
    async [RoomQueryYtVideoProgress]() {
      const secondsElapsed = await player.getCurrentSecondsElapsed()

      wsConnRef.current?.sendJson({
        type: "room.state.yt_video_progress",
        data: {
          seconds_elapsed: secondsElapsed,
        }
      })
    },

    //     playerState.current.playState = PlayState.PLAYING
    //     playerState.current.secondsElapsed = data.seconds_elapsed
    //
    //     await player.seekTo(data.seconds_elapsed)
    //     await player.playVideo()
    //
    //     incrementSecondsElapsedIntervalIds.current.push(setInterval(incrementSecondsElapsed, 1000))
    //   },
    //   async [RoomEventYtVideoPaused](data) {
    //     playerState.current.playState = PlayState.PAUSED
    //     playerState.current.secondsElapsed = data.seconds_elapsed
    //
    //     clearIntervals(incrementSecondsElapsedIntervalIds.current)
    //
    //     await player.seekTo(data.seconds_elapsed)
    //     player.pauseVideo()
    //   },
    //   async [RoomEventYtVideoSeeked](data) {
    //     playerState.current.secondsElapsed = data.second_to_seek_to
    //
    //     player.seekTo(data.second_to_seek_to)
    //   },
    //   async [RoomEventYtVideoProgressUpdated](data) {
    //     clearIntervals(incrementSecondsElapsedIntervalIds.current)
    //     incrementSecondsElapsedIntervalIds.current.push(setInterval(incrementSecondsElapsed, 1000))
    //
    //     playerState.current.secondsElapsed = data.seconds_elapsed
    //   },
    //   async [RoomEventUsersUpdated](data) {
    //     setOwnerName(data.owner_id)
    //     setViewerNames(data.viewer_ids)
    //   },
    //   async[RoomQueryYtVideoProgress]() {
    //     player.getCurrentSecondsElapsed().then((secondsElapsed) => {
    //       wsConnRef.current?.sendJson({
    //         type: RoomStateYtVideoProgress,
    //         data: { seconds_elapsed: secondsElapsed }
    //       })
    //     })
    //   }
    // }

  }
  return handlers
}
