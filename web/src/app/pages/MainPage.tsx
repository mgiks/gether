import "./MainPage.scss"
import { useRef } from "react"
import { useCreateRoom } from "../../features/room/hooks/useCreateRoom"
import JoinRoomModal from "../../features/room/components/JoinRoomModal"
import { useJoinRoom } from "../../features/room/hooks/useJoinRoom"

function MainPage() {
  const modalRef = useRef<HTMLDialogElement | null>(null)
  const modalInputRef = useRef<HTMLInputElement | null>(null)
  const openModal = () => {
    modalRef.current?.showModal()
    modalInputRef.current?.focus()
  }
  const closeModal = () => { modalRef.current?.close() }

  const createRoomHandler = useCreateRoom("1", 3)
  const joinRoomHandler = useJoinRoom(Math.floor(Math.random() * 100).toString())

  return (
    <div className="main-page">
      <button onClick={createRoomHandler}>
        Create room
      </button>

      <button onClick={openModal}>
        Join room
      </button>

      <JoinRoomModal
        ref={modalRef}
        inputRef={modalInputRef}
        onCloseButtonClick={closeModal}
        onJoin={joinRoomHandler}
      />
    </div>
  )
}

export default MainPage
