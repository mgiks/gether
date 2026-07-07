import { BACKEND_API_URL } from "../../../consts"
import { getGuestTokenCookie } from "../../auth/api/api"
import type { RoomModel } from "../types/types"

const ROOMS_API_ENDPOINT = "/rooms"

export async function createRoom(maxViewers: number) {
  const response = await fetchRoomWithGuestRecovery(maxViewers)

  if (!response.ok) {
    throw new Error(
      `failed to create room: ${response.status} ${response.statusText}`
    )
  }

  const room = response.json().then((resp) => resp as RoomModel)
  return room
}

async function fetchRoomWithGuestRecovery(maxViewers: number) {
  const response = await fetchRoom(maxViewers)

  if (response.status !== 401) {
    return response
  }

  await getGuestTokenCookie()

  return fetchRoom(maxViewers)
}

async function fetchRoom(maxViewers: number) {
  return fetch(`${BACKEND_API_URL}${ROOMS_API_ENDPOINT}`, {
    method: "POST",
    body: JSON.stringify({
      max_viewers: maxViewers,
    }),
    credentials: "include"
  })
}
