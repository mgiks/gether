import { useContext } from "react";
import { AuthContext } from "../context/AuthContext";

export function useAuthToken() {
  return useContext(AuthContext)
}

