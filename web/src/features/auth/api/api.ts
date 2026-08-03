import { BACKEND_API_URL } from "../../../consts";
import { apiCall } from "../../../utils/api";
import type {
  AccessTokenResponse,
  LogInRequest,
  SignUpRequest,
  SignUpResponse,
} from "../types/api";

const TOKEN_ENDPOINT = "tokens";
const AUTH_ENDPOINT = "auth";

export async function getGuestAccessToken() {
  return apiCall<AccessTokenResponse>(`${BACKEND_API_URL}/${TOKEN_ENDPOINT}/guest-token`, {
    method: "POST",
    credentials: "include",
  });
}

export async function signUp(request: SignUpRequest) {
  return apiCall<SignUpResponse>(`${BACKEND_API_URL}/${AUTH_ENDPOINT}/signup`, {
    method: "POST",
    body: JSON.stringify(request),
  });
}

export async function logIn(request: LogInRequest) {
  return apiCall<AccessTokenResponse>(`${BACKEND_API_URL}/${AUTH_ENDPOINT}/login`, {
    method: "POST",
    body: JSON.stringify(request),
    credentials: "include",
  });
}

export async function refreshUserAccessToken() {
  return apiCall<AccessTokenResponse>(`${BACKEND_API_URL}/${TOKEN_ENDPOINT}/refresh`, {
    method: "POST",
    credentials: "include",
  });
}
