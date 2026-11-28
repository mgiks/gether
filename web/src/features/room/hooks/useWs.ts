import { useContext } from "react";
import { WsConnContext } from "../context/WsConnContext";
import type { WsConn, WsMsgOutgoing } from "../types/ws";

export function useWs() {
  const { getWsConn, setWsConn: setWsConnTo } = useContext(WsConnContext);

  const sendWsMsg = (msg: WsMsgOutgoing) => {
    getWsConn()?.conn?.send(JSON.stringify(msg));
  };

  const closeWsConn = (code?: number, reason?: string) => {
    getWsConn()?.conn?.close(code, reason);
  };

  const setWsConn = (wsConn: WsConn) => {
    closeWsConn();
    setWsConnTo(wsConn);
  };

  return { sendWsMsg, closeWsConn, setWsConn };
}
