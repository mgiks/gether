import type React from "react"
import { BACKEND_API_URL } from "../../../consts"
import { getGuestToken } from "../../auth/api/api"
import type { RoomModel } from "../types/types"
import type { ApiResponse } from "../../../types/types"

const ROOMS_API_ENDPOINT = "/rooms"

export async function createRoom(maxViewers: number, authToken: string, setAuthToken: React.Dispatch<string>) {
  const response = await fetchRoomWithGuestRecovery(maxViewers, authToken, setAuthToken)

  if (!response.ok) {
    throw new Error(
      `failed to create room: ${response.status} ${response.statusText}`
    )
  }

  const room = response.json().then((resp) => (resp as ApiResponse).data as RoomModel)
  return room
}

async function fetchRoomWithGuestRecovery(maxViewers: number, authToken: string, setAuthToken: React.Dispatch<string>) {
  const response = await fetchRoom(maxViewers, authToken)

  if (response.status !== 401) {
    return response
  }

  const guestToken = await getGuestToken()
  setAuthToken(guestToken)

  return fetchRoom(maxViewers, guestToken)
}

async function fetchRoom(maxViewers: number, authToken: string) {
  return fetch(`${BACKEND_API_URL}${ROOMS_API_ENDPOINT}`, {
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
