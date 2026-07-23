import { useContext } from "react";
import { WsConnContext } from "../context/WsConnContext";
import type { WsMsgOutgoing } from "../types/ws";

export function useWs() {
  const { getWsConn, setWsConn: setWsConnTo } = useContext(WsConnContext);

  const sendWsMsg = (msg: WsMsgOutgoing) => {
    getWsConn()?.send(JSON.stringify(msg));
  };

  const closeWsConn = (code?: number, reason?: string) => {
    getWsConn()?.close(code, reason);
  };

  const setWsConn = (conn: WebSocket) => {
    closeWsConn();
    setWsConnTo(conn);
  };

  return { sendWsMsg, closeWsConn, setWsConn };
}
