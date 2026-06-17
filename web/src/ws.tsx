let wsConn: null | WebSocket = null

export function getWSconn(url: string) {
  if (!wsConn) {
    wsConn = new WebSocket(url)
  }
  return wsConn
}

export function setWsConn(url: string) {
  wsConn?.close()
  wsConn = new WebSocket(url)
  return wsConn
}
