import { BACKEND_API_URL } from "../../../consts"
import type { CreateGuestAccessTokenResponse } from "../types/api"

const TOKEN_ENDPOINT = "tokens"

export async function getAuthToken() {
  return fetch(`${BACKEND_API_URL}/${TOKEN_ENDPOINT}/guest-token`, { method: "POST" })
    .then((resp) => resp.json())
    .then((jsonResp) => (jsonResp as CreateGuestAccessTokenResponse).data.access_token)
}
