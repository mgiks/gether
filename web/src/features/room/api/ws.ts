import { BACKEND_WS_URL } from "../../../consts"
import { RoomCmdSetYtVideo, type RoomContracts, type RoomMsgData, } from "../contracts"

type MessageType = RoomContracts
type MessageData = RoomMsgData

type WsMsg = {
  type: MessageType,
  data: MessageData,
}

export type WsMsgHandler = (data: MessageData) => void
export type WsMsgHandlers = Map<MessageType, WsMsgHandler>

export const exampleVideoId = "8HBDE-msUjw"
const ROOMS_WS_ENDPOINT = "/rooms/"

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

    if (handlers.has(payload.type)) {
      handlers.get(payload.type)!(payload.data)
    } else {
      console.error("Unknown message type:", payload.type)
    }
  })

  return conn
}
