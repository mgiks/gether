import { useNavigate } from "react-router"
import "./MainPage.scss"
import React, { useRef } from "react"
import { BACKEND_API_URL } from "../../consts"
import { backendEndpoints } from "../../types/contracts"
import type { RoomPageLocationState } from "./types/types"

type CreateRoomResponse = {
  id: number
  owner_id: number
  max_viewers: number
  room_code: string
}

function MainPage() {
  const JoinRooomModalRef = useRef<HTMLDialogElement | null>(null)
  const openJoinRoomModal = () => { JoinRooomModalRef.current?.showModal() }
  const closeJoinRoomModal = () => { JoinRooomModalRef.current?.close() }

  const navigate = useNavigate()

  const createRoomHandler = async () => {
    const room = await fetch(
      `${BACKEND_API_URL}${backendEndpoints.API_ROOMS}`,
      {
        method: "POST",
        body: JSON.stringify(
          {
            owner_id: 1,
            max_viewers: 2,
          }
        )
      }
    ).then((resp) => resp.json())
      .then((room) => room as CreateRoomResponse)

    const roomPageLocationState: RoomPageLocationState = {
      userRole: "owner"
    }

    navigate(`/rooms/${room.id}`, { state: roomPageLocationState })
  }

  const joinRoomHandler: React.SubmitEventHandler<HTMLFormElement> = (ev: React.SubmitEvent<HTMLFormElement>) => {
    ev.preventDefault()

    const formData = new FormData(ev.currentTarget)

    const roomId = formData.get("roomId")

    const roomPageLocationState: RoomPageLocationState = {
      userRole: "viewer"
    }

    navigate(`/rooms/${roomId}`, { state: roomPageLocationState })
  }

  return (
    <div className="main-page">
      <button onClick={createRoomHandler}>
        Create room
      </button>
      <button onClick={openJoinRoomModal}>
        Join room
      </button>
      <JoinRoomModal
        ref={JoinRooomModalRef}
        closeModal={closeJoinRoomModal}
        joinRoomHandler={joinRoomHandler}
      />
    </div>
  )
}

type JoinRoomModalProps = {
  ref: React.RefObject<HTMLDialogElement | null>
  closeModal: () => void
  joinRoomHandler: React.SubmitEventHandler<HTMLFormElement>
}

function JoinRoomModal({ ref, closeModal, joinRoomHandler: joinButtonHandler }: JoinRoomModalProps) {
  return (
    <dialog
      closedby="any"
      className="modal"
      id="join-room-modal"
      ref={ref}
    >
      <div className="modal__header">
        <p>Join Room</p>
        <button className="modal__close-button" onClick={closeModal}>X</button>
      </div>
      <form className="modal__body" onSubmit={joinButtonHandler}>
        <input type="text" name="roomId" placeholder="Enter room's id"></input>
        <button type="submit">Join</button>
      </form>
    </dialog>
  )
}

export default MainPage
