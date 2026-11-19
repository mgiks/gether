import { useEffect, useRef, useState } from "react";
import styles from "./JoinRoomModal.module.scss";
import { useJoinRoom } from "../hooks/useJoinRoom";
import { getRandomUserName } from "../utils/getRandomUserName";
import { useUserName } from "../../auth/stores/authStore";
import { useAuthToken } from "../../auth/hooks/useAuth";

export type JoinRoomModalProps = {
  roomId: string;
  onJoin: () => void;
};

function JoinRoomModal({ roomId, onJoin }: JoinRoomModalProps) {
  const ref = useRef<HTMLDialogElement>(null);
  const formRef = useRef<HTMLFormElement>(null);

  const [authTokenRequested, setAuthTokenRequested] = useState(false);
  const { getAuthToken } = useAuthToken();

  useEffect(() => {
    getAuthToken().finally(() => {
      setAuthTokenRequested(true);
    });
  }, []);

  useEffect(() => {
    ref.current?.showModal();
  }, [authTokenRequested]);

  const userName = useUserName();
  const defaultUserName = userName || getRandomUserName();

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

  return (
    authTokenRequested && (
      <dialog
        autoFocus
        ref={ref}
        closedby="any"
        className={styles.modal}
        onClose={onClose}
        hidden={!authTokenRequested}
      >
        <div className={styles.modal__header}>
          <p>Join Room</p>
        </div>
        <form ref={formRef} className={styles.modal__body} method="dialog" onSubmit={onSubmit}>
          <input
            className={styles.input}
            type="text"
            name="userName"
            placeholder="Username"
            defaultValue={defaultUserName}
            maxLength={30}
          />
          <button className={styles.button} type="submit">
            Join
          </button>
        </form>
      </dialog>
    )
  );
}

export default JoinRoomModal;
