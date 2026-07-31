import { BACKEND_API_URL } from "../../../consts";
import { apiCall } from "../../../utils/api";
import type {
  CreateChatMessageRequest,
  CreateChatMessageResponse,
  CreateRoomAccessTokenRequest as CreateRoomEntryTokenRequest,
  CreateRoomAccessTokenResponse as CreateRoomEntryTokenResponse,
  CreateRoomRequest,
  CreateRoomResponse,
} from "../types/api";

const ROOMS_API_ENDPOINT = "rooms";

export async function createRoom(request: CreateRoomRequest, authToken: string) {
  return apiCall<CreateRoomResponse>(`${BACKEND_API_URL}/${ROOMS_API_ENDPOINT}`, {
    method: "POST",
    credentials: "include",
    body: JSON.stringify({
      max_viewers: request.maxViewers,
    }),
    headers: {
      Authorization: `Bearer ${authToken}`,
    },
  });
}

export async function createRoomEntryToken(
  request: CreateRoomEntryTokenRequest,
  authToken: string,
) {
  return apiCall<CreateRoomEntryTokenResponse>(
    `${BACKEND_API_URL}/${ROOMS_API_ENDPOINT}/${request.roomId}/entry-tokens`,
    {
      method: "POST",
      credentials: "include",
      headers: {
        Authorization: `Bearer ${authToken}`,
      },
    },
  );
}

export async function createChatMessage(request: CreateChatMessageRequest, authToken: string) {
  return apiCall<CreateChatMessageResponse>(
    `${BACKEND_API_URL}/${ROOMS_API_ENDPOINT}/${request.roomId}/chat-messages`,
    {
      method: "POST",
      credentials: "include",
      body: JSON.stringify({
        message: request.message,
      }),
      headers: {
        Authorization: `Bearer ${authToken}`,
      },
    },
  );
}
