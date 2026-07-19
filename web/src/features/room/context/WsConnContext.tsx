import React, { createContext, useRef } from "react";

export const WsConnContext = createContext<{
  getWsConn: () => WebSocket | undefined;
  setWsConn: (conn: WebSocket) => void;
}>({
  getWsConn: () => undefined,
  setWsConn: () => {},
});

function WsConnProvider({ children }: React.PropsWithChildren) {
  const wsConnRef = useRef<WebSocket | undefined>(undefined);

  const setWsConn = (conn: WebSocket) => {
    wsConnRef.current = conn;
  };

  const getWsConn = () => {
    return wsConnRef.current;
  };

  return (
    <WsConnContext.Provider value={{ getWsConn, setWsConn }}>{children}</WsConnContext.Provider>
  );
}

export default WsConnProvider;
