import { getGuestToken } from "../../auth/api/api";
import { useAuthToken } from "../../auth/hooks/useAuth";
import { createRoomAccessToken } from "../api/api";
import { connectToRoomWs } from "../api/ws";
import type { WsMsgHandlers } from "../types/ws";

export function useJoinRoom(roomId: string, wsMsgHandlers: WsMsgHandlers) {
  const { authToken, setAuthToken } = useAuthToken();

  return async (userName: string) => {
    let resp = await createRoomAccessToken(roomId, authToken);

    if (resp.responseStatus === 401) {
      const token = await getGuestToken();
      setAuthToken(token);

      resp = await createRoomAccessToken(roomId, token);
    }

    let { wsConn } = connectToRoomWs(roomId, userName, resp.roomAccessToken, wsMsgHandlers);
    return wsConn;
  };
}
