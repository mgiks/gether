import type React from "react";
import { createContext, useRef } from "react";
import type { AccessToken } from "../types/token";

export const AccessTokenContext = createContext<{
  getAccessToken: () => AccessToken;
  setAccessToken: (token: AccessToken) => void;
}>({
  getAccessToken: () => {
    return { value: "", expires_at_seconds: -1 };
  },
  setAccessToken: () => {},
});

function AccessTokenProvider({ children }: React.PropsWithChildren) {
  const accessTokenRef = useRef<AccessToken>({ value: "", expires_at_seconds: -1 });

  const getAccessToken = () => {
    return accessTokenRef.current;
  };

  const setAccessToken = (token: AccessToken) => {
    accessTokenRef.current = token;
  };

  return (
    <AccessTokenContext value={{ getAccessToken, setAccessToken }}>{children}</AccessTokenContext>
  );
}

export default AccessTokenProvider;
