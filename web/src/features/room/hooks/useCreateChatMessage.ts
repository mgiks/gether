import { createChatMessage } from "../api/api";
import { useAuthToken } from "../../auth/hooks/useAuth";

export function useCreateChatMessage() {
  const { getAuthToken } = useAuthToken();

  const createChatMessageHandler = async (roomId: string, message: string | undefined) => {
    if (!message) {
      return;
    }

    try {
      const token = await getAuthToken();
      await createChatMessage({ roomId, message }, token.value);
    } catch (err) {
      console.log(err);
    }
  };

  return { createChatMessageHandler };
}
