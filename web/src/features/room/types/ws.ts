import type { RoomIncoming, RoomOutgoing } from "./contracts";

export type WsConn = {
  intentionalDisconnect: boolean;
  conn: WebSocket | null;
  connect: () => void;
};

export type WsMsgOutgoing = {
  [K in keyof RoomOutgoing]: {
    type: K;
    data: RoomOutgoing[K];
  };
}[keyof RoomOutgoing];

export type WsMsgIncoming = {
  [K in keyof RoomIncoming]: {
    type: K;
    data: RoomIncoming[K];
  };
}[keyof RoomIncoming];
