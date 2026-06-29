export type JoinRoomModalProps = {
  ref: React.RefObject<HTMLDialogElement | null>
  inputRef: React.RefObject<HTMLInputElement | null>
  onCloseButtonClick: () => void
  onJoin: React.SubmitEventHandler<HTMLFormElement>
}

function JoinRoomModal({ ref, inputRef, onCloseButtonClick, onJoin }: JoinRoomModalProps) {
  return (
    <dialog
      closedby="any"
      className="modal"
      id="join-room-modal"
      ref={ref}
    >
      <div className="modal__header">
        <p>Join Room</p>
        <button className="modal__close-button" onClick={onCloseButtonClick}>X</button>
      </div>
      <form className="modal__body" onSubmit={onJoin}>
        <input type="text" name="roomId" placeholder="Enter room's id" ref={inputRef} />
        <button type="submit">Join</button>
      </form>
    </dialog>
  )
}

export default JoinRoomModal
