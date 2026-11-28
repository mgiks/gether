import { useAuthToken } from "../../auth/hooks/useAuth";
import { createRoomEntryToken } from "../api/api";
import { connectToRoomWs } from "../api/ws";
import { useWs } from "./useWs";

export function useJoinRoom() {
  const { getAuthToken } = useAuthToken();
  const { setWsConn } = useWs();

  const joinRoomHandler = async (roomId: string, userName: string) => {
    try {
      const wsConn = connectToRoomWs(roomId, userName, getEntryToken);
      setWsConn(wsConn);
    } catch (err) {
      console.log(err);
    }
  };

  const getEntryToken = async (roomId: string) => {
    const token = await getAuthToken();
    const resp = await createRoomEntryToken({ roomId }, token.value);
    return resp.data.token;
  };

  return { joinRoomHandler };
}
