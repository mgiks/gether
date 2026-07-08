export type JoinRoomModalProps = {
  defaultInputValue: string
  onSubmit: (ev: React.SubmitEvent<HTMLFormElement>) => void
}

function JoinRoomModal({ defaultInputValue, onSubmit }: JoinRoomModalProps) {
  return (
    <dialog
      closedby="any"
      className="modal"
      id="join-room-modal"
    >
      <div className="modal__header">
        <p>Join Room</p>
      </div>
      <form className="modal__body" onSubmit={onSubmit}>
        <input type="text" name="userName" placeholder="Username" defaultValue={defaultInputValue} />
        <button type="submit">Join</button>
      </form>
    </dialog>
  )
}

export default JoinRoomModal
