import { useNavigate } from "react-router";
import { createRoom } from "../api/api";
import { roomPath, type RoomRouteState } from "../../../app/routes/room";

export function useCreateRoom(ownerId: number, maxViewers: number) {
  const navigate = useNavigate()

  const roomPageLocationState: RoomRouteState = {
    userRole: "viewer"
  }

  return async () => {
    const room = await createRoom(ownerId, maxViewers)
    const roomId = room.id.toString()

    navigate(roomPath(roomId), { state: roomPageLocationState })
  }
}
