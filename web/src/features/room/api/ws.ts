import { BACKEND_WS_URL } from "../../../consts"
import { RoomCmdSetYtVideo, type RoomCommands, type RoomEvents } from "../contracts"
import type { UserRole } from "../types/types"

export type WsMsgOutgoing = {
  [K in keyof RoomCommands]: {
    type: K,
    data: RoomCommands[K],
  }
}[keyof RoomCommands]

export type WsMsgIncoming = {
  [K in keyof RoomEvents]: {
    type: K,
    data: RoomEvents[K],
  }
}[keyof RoomEvents]

export type WsMsgHandlers = {
  [K in keyof RoomEvents]:
  (data: RoomEvents[K]) => Promise<void>;
}

export const exampleVideoId = "8HBDE-msUjw"
const ROOMS_WS_ENDPOINT = "/rooms/"

export type WsConn = {
  conn: WebSocket
  sendJson: (data: WsMsgOutgoing) => void
  close: () => void
}

export function connectToRoom(
  roomId: string,
  userId: string,
  role: UserRole,
  handlers: WsMsgHandlers
) {
  const conn = new WebSocket(`${BACKEND_WS_URL}${ROOMS_WS_ENDPOINT}${roomId}?userId=${userId}`)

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

  if (role === "owner") {
    wsConn.conn.addEventListener("open", () => {
      const msg: WsMsgOutgoing = {
        type: RoomCmdSetYtVideo,
        data: {
          video_id: exampleVideoId,
        }
      }
      wsConn.sendJson(msg)
    })
  }

  if (role === "viewer") {
    const dispatch = async <K extends keyof RoomEvents>(
      handlers: Partial<WsMsgHandlers>,
      msg: { type: K, data: RoomEvents[K] }
    ) => {
      await handlers[msg.type]?.(msg.data)
    }

    conn.addEventListener("message", async (ev) => {
      const payload = JSON.parse(ev.data) as WsMsgIncoming

      await dispatch(handlers, payload)
    })
  }

  return wsConn
}
