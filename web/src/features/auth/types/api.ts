import type { ApiResponse } from "../../../types/types";
import type { AccessToken } from "./token";
import type { User } from "./user";

export type SignUpRequest = {
  username: string;
  email: string;
  password: string;
};

export type LogInRequest = {
  email: string;
  password: string;
};

export type SignUpResponse = ApiResponse<User>;
export type LogInResponse = ApiResponse<AccessToken>;
export type CreateGuestAccessTokenResponse = ApiResponse<AccessToken>;
