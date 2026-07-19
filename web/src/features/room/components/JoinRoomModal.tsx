import { useEffect, useRef } from "react";
import { useJoinRoomModalHandlers } from "../hooks/useJoinRoomModalsHandlers";
import "./JoinRoomModal.scss";

export type JoinRoomModalProps = {
  roomId: string;
  onJoin: () => void;
};

function JoinRoomModal({ roomId, onJoin }: JoinRoomModalProps) {
  const ref = useRef<HTMLDialogElement>(null);
  const formRef = useRef<HTMLFormElement>(null);
  const { onSubmit, onClose } = useJoinRoomModalHandlers(formRef, roomId, onJoin);

  useEffect(() => {
    ref.current?.showModal();
  }, []);

  return (
    <dialog ref={ref} closedby="any" className="modal" onClose={onClose}>
      <div className="modal__header">
        <p>Join Room</p>
      </div>
      <form ref={formRef} className="modal__body" method="dialog" onSubmit={onSubmit}>
        <input type="text" name="userName" placeholder="Username" />
        <button type="submit">Join</button>
      </form>
    </dialog>
  );
}

export default JoinRoomModal;
