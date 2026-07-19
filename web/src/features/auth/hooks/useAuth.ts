import { useContext } from "react";
import { AccessTokenContext } from "../context/AccessTokenProvider";
import { getGuestAccessToken, refreshUserAccessToken } from "../api/api";
import type { AccessToken } from "../types/token";
import type { AccessTokenResponse } from "../types/api";

export function useAuthToken() {
  const { getAccessToken, setAccessToken } = useContext(AccessTokenContext);

  const accessToken = getAccessToken();

  const getAuthToken = async () => {
    const expiresInSeconds = accessToken.expires_at_seconds - Date.now() / 1000;

    if (expiresInSeconds > 30) {
      return accessToken.value;
    }

    let resp: AccessTokenResponse | undefined;

    try {
      resp = (await refreshUserAccessToken()).data;
    } catch (err) {}

    try {
      resp = (await getGuestAccessToken()).data;
    } catch (err) {
      throw new Error("Unable to obtain a valid access token", { cause: err });
    }

    setAuthToken(resp.access_token, resp.expires_in_seconds);
    return resp.access_token;
  };

  const setAuthToken = (token: string, expires_in_seconds: number) => {
    const expiresAtSeconds = expires_in_seconds + Date.now() / 1000;

    const accessToken: AccessToken = {
      value: token,
      expires_at_seconds: expiresAtSeconds,
    };

    setAccessToken(accessToken);
  };

  return { getAuthToken, setAuthToken };
}
