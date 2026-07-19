export type SignUpRequest = {
  username: string;
  email: string;
  password: string;
};

export type SignUpResponse = {
  id: string;
  created_at: string;
};

export type LogInRequest = {
  email: string;
  password: string;
};

export type AccessTokenResponse = {
  access_token: string;
  expires_in_seconds: number;
};
