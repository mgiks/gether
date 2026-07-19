import { useJoinRoom } from "./useJoinRoom";

export function useJoinRoomModalHandlers(
  formRef: React.RefObject<HTMLFormElement | null>,
  roomId: string,
  onJoin: () => void,
) {
  const defaultUserName = getRandomUserName();
  const { joinRoomHandler } = useJoinRoom();

  const onSubmit: React.SubmitEventHandler<HTMLFormElement> = async (ev) => {
    const formData = new FormData(ev.currentTarget);
    let userName = formData.get("userName")?.toString() || defaultUserName;

    joinRoomHandler(roomId, userName);
    onJoin();
  };

  const onClose: React.ReactEventHandler<HTMLDialogElement> = async () => {
    if (!formRef.current) {
      return;
    }

    const formData = new FormData(formRef.current);
    let userName = formData.get("userName")?.toString() || defaultUserName;

    joinRoomHandler(roomId, userName);
    onJoin();
  };

  return { onSubmit, onClose };
}

function getRandomUserName() {
  return "randomUserName";
}
