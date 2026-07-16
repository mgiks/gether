import type React from "react"
import { BACKEND_WS_URL } from "../../../consts"
import {
  RoomEventYtVideoSet, RoomEventYtVideoPaused, RoomEventYtVideoSeeked, RoomCmdSetYtVideo,
  type RoomIncoming, RoomEventYtVideoPlayed, RoomEventUsersUpdated,
  RoomQueryPlayerState,
  RoomInfoPlayerState,
  RoomEventYtVideoEnded
} from "../types/contracts"
import type { WsConn, WsMsgHandlers, WsMsgIncoming, WsMsgOutgoing } from "../types/ws"
import { exampleVideoId, type RoomStateAction } from "../reducers/roomStateReducer"
import { PlayState, type Player } from "../types/player"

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
  player: Player,
  currentYtVideoId: string,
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
    [RoomEventYtVideoEnded](data) {
      dispatch({
        type: "VIDEO_ENDED",
        secondsElapsed: data.seconds_elapsed,
      })
    },
    [RoomEventYtVideoSeeked](data) {
      dispatch({
        type: "VIDEO_SEEKED",
        secondToSeekTo: data.second_to_seek_to
      })
    },
    [RoomEventUsersUpdated](data) {
      dispatch({
        type: "USERS_UPDATED",
        users: data.users,
      })
    },
    async [RoomQueryPlayerState](_) {
      wsConnRef.current?.sendJson({
        type: "room.info.player_state",
        data: {
          play_state: await player.getPlayStateString(),
          seconds_elapsed: await player.getCurrentSecondsElapsed(),
          yt_video_id: currentYtVideoId,
        }
      })
    },
    [RoomInfoPlayerState](data) {
      let playState: PlayState = -1

      switch (data.play_state) {
        case "playing":
          playState = PlayState.PLAYING
          break;
        case "paused":
          playState = PlayState.PAUSED
          break;
        default:
          playState = PlayState.UNSTARTED
          break;
      }

      dispatch({
        type: "UPDATE_PLAYER_STATE",
        secondsElapsed: data.seconds_elapsed,
        videoId: data.yt_video_id,
        playState: playState,
      })
    }
  }
  return handlers
}
