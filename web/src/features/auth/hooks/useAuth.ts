import { useContext } from "react";
import { AccessTokenContext } from "../context/AccessTokenProvider";
import { getGuestAccessToken, refreshUserAccessToken } from "../api/api";
import type { AccessToken } from "../types/token";
import type { AccessTokenResponse } from "../types/api";
import { authActions } from "../stores/authStore";
import { jwtDecode, type JwtPayload } from "jwt-decode";

export function useAuthToken() {
  const { getAccessToken, setAccessToken } = useContext(AccessTokenContext);
  const { setIsLoggedIn, setUserId } = authActions();

  const accessToken = getAccessToken();

  const getAuthToken = async () => {
    const expiresInSeconds = accessToken.expires_at_seconds - Date.now() / 1000;

    if (expiresInSeconds > 30) {
      return accessToken.value;
    }

    let resp: AccessTokenResponse | undefined;

    try {
      resp = (await refreshUserAccessToken()).data;
      setIsLoggedIn(true);

      const decoded = jwtDecode<JwtPayload>(resp.access_token);
      setUserId(decoded.sub!);
    } catch (err) {
      try {
        resp = (await getGuestAccessToken()).data;
        setIsLoggedIn(false);

        const decoded = jwtDecode<JwtPayload>(resp.access_token);
        setUserId(decoded.sub!);
      } catch (err) {
        throw new Error("Unable to obtain a valid access token", { cause: err });
      }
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
