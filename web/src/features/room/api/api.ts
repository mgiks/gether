import { BACKEND_API_URL } from "../../../consts"
import type { ApiResponse } from "../../../types/types"
import type { RoomModel } from "../types/room"
import type { TokenModel } from "../types/token"

const ROOMS_API_ENDPOINT = "rooms"

export async function createRoom(maxViewers: number, authToken: string): Promise<{ room: RoomModel, responseStatus: number }> {
  const response = await fetchRoom(maxViewers, authToken)

  if (!response.ok) {
    return {
      room: { id: "", owner_id: "", max_viewers: 0, room_code: "", },
      responseStatus: response.status
    }
  }

  const room = await response.json().then((resp) => (resp as ApiResponse).data as RoomModel)

  return { room, responseStatus: response.status }
}

async function fetchRoom(maxViewers: number, authToken: string) {
  return fetch(`${BACKEND_API_URL}/${ROOMS_API_ENDPOINT}`, {
    headers: {
      "Authorization": `Bearer ${authToken}`
    },
    method: "POST",
    body: JSON.stringify({
      max_viewers: maxViewers,
    }),
    credentials: "include"
  })
}

export async function createRoomAccessToken(roomId: string, authToken: string): Promise<{ roomAccessToken: string, responseStatus: number }> {
  const response = await fetchRoomAccessToken(roomId, authToken)

  if (!response.ok) {
    return { roomAccessToken: "", responseStatus: response.status }
  }

  const roomAccessToken = await response.json().then((resp) => ((resp as ApiResponse).data as TokenModel).token)

  return { roomAccessToken, responseStatus: response.status }
}

async function fetchRoomAccessToken(roomId: string, authToken: string) {
  return fetch(`${BACKEND_API_URL}/${ROOMS_API_ENDPOINT}/${roomId}/access-token`, {
    headers: {
      "Authorization": `Bearer ${authToken}`
    },
    method: "POST",
    credentials: "include"
  })
}
