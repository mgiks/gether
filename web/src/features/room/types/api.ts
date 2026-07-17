import type { ApiResponse } from "../../../types/types";
import type { RoomModel } from "./room";
import type { Token } from "./token";

export type CreateRoomResponse = ApiResponse<RoomModel>
export type CreateRoomAccessTokenResponse = ApiResponse<Token>
