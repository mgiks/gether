export type CreateRoomRequest = {
  maxViewers: number;
};

export type CreateRoomResponse = {
  id: string;
  owner_id: string;
  max_viewers: number;
  room_code: string;
  created_at: string;
};

export type CreateRoomAccessTokenRequest = {
  roomId: string;
};

export type CreateRoomAccessTokenResponse = {
  token: string;
};

export type CreateChatMessageRequest = {
  roomId: string;
  message: string;
};

export type CreateChatMessageResponse = {
  id: number;
  user_id: string;
  room_id: string;
  content: string;
  created_at: string;
};
