export type CreateRoomRequest = {
  maxViewers: number;
};

export type CreateRoomResponse = {
  id: string;
  owner_id: string;
  max_viewers: number;
  room_code: string;
};

export type CreateRoomAccessTokenRequest = {
  roomId: string;
};

export type CreateRoomAccessTokenResponse = {
  token: string;
};
