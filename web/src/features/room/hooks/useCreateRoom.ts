import { useNavigate } from "react-router";
import { createRoom } from "../api/api";
import { roomPath } from "../../../app/routes/room";
import { useAuthToken } from "../../auth/hooks/useAuth";
import { getGuestToken } from "../../auth/api/api";

export function useCreateRoom(maxViewers?: number) {
  const navigate = useNavigate();
  const { authToken, setAuthToken } = useAuthToken();

  return async () => {
    if (!maxViewers) {
      maxViewers = 3;
    }

    let resp = await createRoom(maxViewers, authToken);

    if (resp.responseStatus === 401) {
      const token = await getGuestToken();
      setAuthToken(token);

      resp = await createRoom(maxViewers, token);
    }

    navigate(roomPath(resp.room.id), {
      state: "owner",
    });
  };
}
