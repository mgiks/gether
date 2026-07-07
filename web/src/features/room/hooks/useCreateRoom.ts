import { useNavigate } from "react-router";
import { createRoom } from "../api/api";
import { roomPath, type RoomRouteState } from "../../../app/routes/room";

export function useCreateRoom(maxViewers?: number) {
  const navigate = useNavigate()

  const roomPageLocationState: RoomRouteState = {
    userRole: "owner",
  }

  return async () => {
    if (!maxViewers) {
      maxViewers = 3
    }

    const room = await createRoom(maxViewers)
    const roomId = room.id.toString()

    navigate(roomPath(roomId), { state: roomPageLocationState })
  }
}
