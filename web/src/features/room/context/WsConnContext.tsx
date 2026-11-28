import React, { createContext, useRef } from "react";
import type { WsConn } from "../types/ws";

export const WsConnContext = createContext<{
  getWsConn: () => WsConn | null;
  setWsConn: (wsConn: WsConn) => void;
}>({
  getWsConn: () => null,
  setWsConn: () => {},
});

function WsConnProvider({ children }: React.PropsWithChildren) {
  const wsConnRef = useRef<WsConn | null>(null);

  const setWsConn = (wsConn: WsConn) => {
    wsConnRef.current = wsConn;
  };

  const getWsConn = () => {
    return wsConnRef.current;
  };

  return (
    <WsConnContext.Provider value={{ getWsConn, setWsConn }}>{children}</WsConnContext.Provider>
  );
}

export default WsConnProvider;
