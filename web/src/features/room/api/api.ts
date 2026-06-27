import { BACKEND_API_URL } from "../../../consts"
import type { Room } from "../types/types"

const ROOMS_API_ENDPOINT = "/rooms"

export type CreateRoomResponse = Room

export async function createRoom(ownerId: number, maxViewers: number) {
  const room = await fetch(
    `${BACKEND_API_URL}${ROOMS_API_ENDPOINT}`,
    {
      method: "POST",
      body: JSON.stringify(
        {
          owner_id: ownerId,
          max_viewers: maxViewers,
        }
      )
    }
  ).then((resp) => resp.json())
    .then((room) => room as CreateRoomResponse)

  return room
}
