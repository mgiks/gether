import { BACKEND_API_URL } from "../../../consts";
import type {
  CreateGuestAccessTokenResponse,
  LogInRequest,
  LogInResponse,
  SignUpRequest,
  SignUpResponse,
} from "../types/api";

const TOKEN_ENDPOINT = "tokens";
const AUTH_ENDPOINT = "auth";

export async function getGuestToken() {
  return fetch(`${BACKEND_API_URL}/${TOKEN_ENDPOINT}/guest-token`, { method: "POST" })
    .then((resp) => resp.json())
    .then((jsonResp) => (jsonResp as CreateGuestAccessTokenResponse).data.access_token);
}

export async function signUp(request: SignUpRequest) {
  return fetch(`${BACKEND_API_URL}/${AUTH_ENDPOINT}/signup`, {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
    },
    body: JSON.stringify(request),
  })
    .then((resp) => resp.json())
    .then((jsonResp) => (jsonResp as SignUpResponse).data);
}

export async function logIn(request: LogInRequest) {
  return fetch(`${BACKEND_API_URL}/${AUTH_ENDPOINT}/login`, {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
    },
    body: JSON.stringify(request),
  })
    .then((resp) => resp.json())
    .then((jsonResp) => (jsonResp as LogInResponse).data);
}
