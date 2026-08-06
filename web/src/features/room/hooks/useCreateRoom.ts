import { createRoom } from "../api/api";
import { useAuthToken } from "../../auth/hooks/useAuth";
import { usePageNavigate } from "../../../hooks/usePageNavigate";

export function useCreateRoom(maxViewers: number = 3) {
  const { navigateToRoom } = usePageNavigate();
  const { getAuthToken } = useAuthToken();

  const createRoomHandler = async () => {
    try {
      const token = await getAuthToken();
      const resp = await createRoom({ maxViewers }, token.value);
      navigateToRoom(resp.data.id, "owner");
    } catch (err) {
      console.log(err);
    }
  };

  return { createRoomHandler };
}
