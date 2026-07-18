import type { ApiResponse } from "../../../types/types";
import type { Room } from "./room";
import type { Token } from "./token";

export type CreateRoomResponse = ApiResponse<Room>;
export type CreateRoomAccessTokenResponse = ApiResponse<Token>;
