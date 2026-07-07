import { BACKEND_API_URL } from "../../../consts"

const AUTH_API_ENDPOINT = "/auth"

export async function getGuestTokenCookie() {
  return fetch(`${BACKEND_API_URL}${AUTH_API_ENDPOINT}/guest-token`, { method: "GET", credentials: "include" })
}
