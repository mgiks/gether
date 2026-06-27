import { useNavigate } from "react-router";
import { createRoom } from "../api/api";
import { roomPath, type RoomRouteState } from "../../../app/routes/room";

export function useCreateRoom(ownerId: string, maxViewers: number) {
  const navigate = useNavigate()

  const roomPageLocationState: RoomRouteState = {
    userRole: "owner",
    userId: ownerId,
  }

  const ownerIdAsInt = Number.parseInt(ownerId)

  return async () => {
    const room = await createRoom(ownerIdAsInt, maxViewers)
    const roomId = room.id.toString()

    navigate(roomPath(roomId), { state: roomPageLocationState })
  }
}
