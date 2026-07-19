import { useReducer } from "react";
import { roomStateReducer, initialRoomState } from "../reducers/roomStateReducer";

export function useRoomState() {
  return useReducer(roomStateReducer, initialRoomState);
}
