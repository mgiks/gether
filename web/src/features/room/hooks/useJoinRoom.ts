import { useNavigate } from "react-router"
import { roomPath, type RoomRouteState } from "../../../app/routes/room"

export function useJoinRoom() {
  const navigate = useNavigate()

  return (ev: React.SubmitEvent<HTMLFormElement>) => {
    ev.preventDefault()

    const formData = new FormData(ev.currentTarget)
    const roomId = formData.get("roomId")?.toString()

    if (!roomId) return

    const state: RoomRouteState = {
      userRole: "viewer",
    }

    navigate(roomPath(roomId), { state: state })
  }
}
