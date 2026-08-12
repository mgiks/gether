import { chatActions } from "../stores/chatStore";
import { playerActions } from "../stores/playerStore";
import { userActions } from "../stores/userStore";

export function clearRoomState() {
  const { clearPlayerState } = playerActions();
  clearPlayerState();

  const { clearUserState } = userActions();
  clearUserState();

  const { clearChatState } = chatActions();
  clearChatState();
}
