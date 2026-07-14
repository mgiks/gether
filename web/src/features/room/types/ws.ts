import type { RoomIncoming, RoomOutgoing } from "./contracts"

export type WsConn = {
  conn: WebSocket
  sendJson: (data: WsMsgOutgoing) => void
  close: () => void
}

export type WsMsgHandlers = {
  [K in keyof RoomIncoming]:
  (data: RoomIncoming[K]) => void;
}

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
