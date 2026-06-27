import { BACKEND_WS_URL } from "../../../consts"
import { RoomCmdSetYtVideo, type RoomContracts, type RoomMsgData, } from "../contracts"

type MessageType = RoomContracts
type MessageData = RoomMsgData

export type WsMsg = {
  type: MessageType,
  data: MessageData,
}

export type WsMsgHandler = (data: MessageData) => void
export type WsMsgHandlers = Map<MessageType, WsMsgHandler>

export const exampleVideoId = "8HBDE-msUjw"
const ROOMS_WS_ENDPOINT = "/rooms/"

export type WsConn = {
  conn: WebSocket
  sendJson: (data: WsMsg) => void
  close: () => void
}

export function connectToRoom(
  roomId: string,
  userId: string,
  role: string,
  handlers: WsMsgHandlers
) {
  const conn = new WebSocket(`${BACKEND_WS_URL}${ROOMS_WS_ENDPOINT}${roomId}?userId=${userId}`)

  if (role === "owner") {
    conn.addEventListener("open", () => {
      const msg: WsMsg = {
        type: RoomCmdSetYtVideo,
        data: {
          video_id: exampleVideoId,
        }
      }

      const payload = JSON.stringify(msg)
      conn.send(payload)
    })
  }

  conn.addEventListener("message", (ev) => {
    const payload = JSON.parse(ev.data) as WsMsg
    console.log("WS MESSAGE", payload)

    if (handlers.has(payload.type)) {
      handlers.get(payload.type)!(payload.data)
    } else {
      console.error("Unknown message type:", payload.type)
    }
  })

  const wsConn: WsConn = {
    conn: conn,
    sendJson(data) {
      const msg = JSON.stringify(data)
      console.log("SENT JSON", msg)
      this.conn.send(msg)
    },
    close() {
      this.conn.close()
    }
  }

  return wsConn
}
