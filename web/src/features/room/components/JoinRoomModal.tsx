import { useEffect, useRef } from "react"
import "./JoinRoomModal.scss"
import type { WsConn } from "../types/ws"

export type JoinRoomModalProps = {
  wsConnRef: React.RefObject<WsConn | null>
  joinRoom: (userName: string) => Promise<WsConn>
  onJoin: () => void
}

function JoinRoomModal({ wsConnRef, joinRoom, onJoin }: JoinRoomModalProps) {
  const ref = useRef<HTMLDialogElement>(null)
  const formRef = useRef<HTMLFormElement>(null)

  const defaultUserName = getRandomUserName()

  const onSubmit: React.SubmitEventHandler<HTMLFormElement> = async (ev) => {
    const formData = new FormData(ev.currentTarget)
    let userName = formData.get("userName")?.toString()

    handleJoinRoom(userName)
  }

  const onClose: React.ReactEventHandler<HTMLDialogElement> = async () => {
    if (!formRef.current) {
      return
    }

    const formData = new FormData(formRef.current)
    let userName = formData.get("userName")?.toString()

    handleJoinRoom(userName)
  }

  const handleJoinRoom = async (userName?: string) => {
    if (!userName) {
      userName = defaultUserName
    }
    wsConnRef.current = await joinRoom(userName)
    onJoin()
  }

  useEffect(() => {
    ref.current?.showModal()

    return () => {
      wsConnRef.current?.close()
    }
  }, [])

  return (
    <dialog
      ref={ref}
      closedby="any"
      className="modal"
      onClose={onClose}
    >
      <div className="modal__header">
        <p>Join Room</p>
      </div>
      <form className="modal__body" method="dialog" onSubmit={onSubmit} >
        <input type="text" name="userName" placeholder="Username" defaultValue={defaultUserName} />
        <button type="submit">Join</button>
      </form>
    </dialog>
  )
}

function getRandomUserName() {
  return "randomUserName"
}

export default JoinRoomModal
