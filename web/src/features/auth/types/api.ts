export type SignUpRequest = {
  username: string;
  email: string;
  password: string;
};

export type SignUpResponse = {
  id: string;
  username: string;
};

export type ConfirmEmailRequest = {
  user_id: string;
  code: string;
};

export type LogInRequest = {
  email: string;
  password: string;
};

export type AccessTokenResponse = {
  access_token: ApiAccessToken;
  user: ApiUser;
};

export type ApiAccessToken = {
  value: string;
  expires_in_seconds: number;
};

export type ApiUser = {
  id: string;
  user_name?: string;
  created_at?: string;
};
