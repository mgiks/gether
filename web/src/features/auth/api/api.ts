import { BACKEND_API_URL } from "../../../consts"
import type { ApiResponse } from "../../../types/types"

const AUTH_API_ENDPOINT = "/auth"

export async function getGuestToken() {
  return fetch(`${BACKEND_API_URL}${AUTH_API_ENDPOINT}/guest-token`, { method: "GET" })
    .then((resp) => resp.json())
    .then((jsonResp) => (jsonResp as ApiResponse).data.token as string)
}
