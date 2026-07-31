import { useEffect, useRef } from "react";
import styles from "./JoinRoomModal.module.scss";
import { useJoinRoom } from "../hooks/useJoinRoom";
import { getRandomUserName } from "../utils/getRandomUserName";

export type JoinRoomModalProps = {
  roomId: string;
  onJoin: () => void;
};

function JoinRoomModal({ roomId, onJoin }: JoinRoomModalProps) {
  const ref = useRef<HTMLDialogElement>(null);
  const formRef = useRef<HTMLFormElement>(null);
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

  useEffect(() => {
    ref.current?.showModal();
  }, []);

  return (
    <dialog ref={ref} closedby="any" className={styles.modal} onClose={onClose}>
      <div className={styles.modal__header}>
        <p>Join Room</p>
      </div>
      <form ref={formRef} className={styles.modal__body} method="dialog" onSubmit={onSubmit}>
        <input type="text" name="userName" placeholder="Username" />
        <button type="submit">Join</button>
      </form>
    </dialog>
  );
}

export default JoinRoomModal;
