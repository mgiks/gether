import { BACKEND_WS_URL } from "../../../consts"
import { getGuestToken } from "../../auth/api/api"
import { RoomCmdSetYtVideo, type RoomOutgoing, type RoomIncoming } from "../contracts"
import type { User } from "../types/types"

export type WsMsgOutgoing = {
  [K in keyof RoomOutgoing]: {
    type: K,
    data: RoomOutgoing[K],
  }
}[keyof RoomOutgoing]

export type WsMsgIncoming = {
  [K in keyof RoomIncoming]: {
    type: K,
    data: RoomIncoming[K],
  }
}[keyof RoomIncoming]

export type WsMsgHandlers = {
  [K in keyof RoomIncoming]:
  (data: RoomIncoming[K]) => Promise<void>;
}

export const exampleVideoId = "8HBDE-msUjw"
const ROOMS_WS_ENDPOINT = "/rooms/"

export type WsConn = {
  conn: WebSocket
  sendJson: (data: WsMsgOutgoing) => void
  close: () => void
}

export async function connectToRoom(
  roomId: string,
  user: User,
  handlers: WsMsgHandlers
) {
  await getGuestToken()

  const conn = new WebSocket(`${BACKEND_WS_URL}${ROOMS_WS_ENDPOINT}${roomId}?userName=${user.name}`)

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

  if (user.role === "owner") {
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

  const dispatch = async <K extends keyof RoomIncoming>(
    handlers: Partial<WsMsgHandlers>,
    msg: { type: K, data: RoomIncoming[K] }
  ) => {
    handlers[msg.type]?.(msg.data)
  }

  conn.addEventListener("message", async (ev) => {
    const payload = JSON.parse(ev.data) as WsMsgIncoming
    console.log(payload)

    await dispatch(handlers, payload)
  })

  return wsConn
}
