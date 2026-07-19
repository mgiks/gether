import { useEffect } from "react";
import { refreshUserAccessToken } from "../api/api";
import { useAuthToken } from "./useAuth";

export function useRefreshAccessToken() {
  const { getAccessToken } = useAuthToken();

  useEffect(() => {
    refreshUserAccessToken().then((resp) => {
      if (!resp.ok) {
        return;
      }

      setAuthToken({
        access_token: resp.result.data.access_token,
        expires_in_seconds: resp.result.data.expires_in_seconds,
      });
    });
  }, []);
}
