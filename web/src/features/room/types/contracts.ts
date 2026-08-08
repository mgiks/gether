import type { ChatMessage } from "./chatMessage";
import type { PlayState } from "./player";
import type { User } from "./user";

export const RoomCmdSetYtVideo = "room.cmd.set_yt_video";
export type RoomCmdSetYtVideoData = {
  video_id: string;
};

export const RoomCmdPauseYtVideo = "room.cmd.pause_yt_video";
export type RoomCmdPauseYtVideoData = {
  seconds_elapsed: number;
};

export const RoomCmdPlayYtVideo = "room.cmd.play_yt_video";
export type RoomCmdPlayYtVideoData = {
  seconds_elapsed: number;
};

export const RoomCmdEndYtVideo = "room.cmd.end_yt_video";
export type RoomCmdEndYtVideoData = {
  seconds_elapsed: number;
};

export const RoomCmdSeekYtVideo = "room.cmd.seek_yt_video";
export type RoomCmdSeekYtVideoData = {
  second_to_seek_to: number;
};

export const RoomEventYtVideoSet = "room.event.yt_video_set";
export type RoomEventYtVideoSetData = {
  video_id: string;
};

export const RoomEventYtVideoPaused = "room.event.yt_video_paused";
export type RoomEvenYtVideoPausedData = {
  seconds_elapsed: number;
};

export const RoomEventYtVideoPlayed = "room.event.yt_video_played";
export type RoomEventYtVideoPlayedData = {
  seconds_elapsed: number;
};

export const RoomEventYtVideoEnded = "room.event.yt_video_ended";
export type RoomEventYtVideoEndedData = {
  seconds_elapsed: number;
};

export const RoomEventYtVideoSeeked = "room.event.yt_video_seeked";
export type RoomEventYtVideoSeekedData = {
  second_to_seek_to: number;
};

export const RoomEventPlayerStateChanged = "room.event.player_state_changed";
export type RoomEventPlayerStateChangedData = {
  yt_video_id: string;
  play_state: PlayState;
  seconds_elapsed: number;
};

export const RoomEventUsersUpdated = "room.event.users_updated";
export type RoomEventUsersUpdatedData = {
  users: User[];
};

export const RoomEventChatMessagesReceived = "room.event.chat_messages_received";
export type RoomEventChatMessagesReceivedData = {
  messages: ChatMessage[];
};

export const RoomRequestPlayerState = "room.request.player_state";
export type RoomRequestPlayerStateData = null;

export const RoomResponsePlayerState = "room.response.player_state";
export type RoomResponsePlayerStateData = {
  yt_video_id: string;
  play_state: PlayState;
  seconds_elapsed: number;
};

export const RoomRequestPing = "room.request.ping";
export type RoomRequestPingData = {
  timestamp: string;
};

export const RoomResponsePong = "room.response.pong";
export type RoomResponsePongData = {
  timestamp: string;
};

export type RoomOutgoing = {
  [RoomCmdSetYtVideo]: RoomCmdSetYtVideoData;
  [RoomCmdPlayYtVideo]: RoomCmdPlayYtVideoData;
  [RoomCmdPauseYtVideo]: RoomCmdPauseYtVideoData;
  [RoomCmdEndYtVideo]: RoomCmdEndYtVideoData;
  [RoomCmdSeekYtVideo]: RoomCmdSeekYtVideoData;
  [RoomResponsePlayerState]: RoomResponsePlayerStateData;
  [RoomResponsePong]: RoomResponsePongData;
};

export type RoomIncoming = {
  [RoomEventYtVideoSet]: RoomEventYtVideoSetData;
  [RoomEventYtVideoPlayed]: RoomEventYtVideoPlayedData;
  [RoomEventYtVideoPaused]: RoomEvenYtVideoPausedData;
  [RoomEventYtVideoEnded]: RoomEventYtVideoEndedData;
  [RoomEventYtVideoSeeked]: RoomEventYtVideoSeekedData;
  [RoomEventPlayerStateChanged]: RoomEventPlayerStateChangedData;
  [RoomEventUsersUpdated]: RoomEventUsersUpdatedData;
  [RoomEventChatMessagesReceived]: RoomEventChatMessagesReceivedData;
  [RoomRequestPlayerState]: RoomRequestPlayerStateData;
  [RoomRequestPing]: RoomRequestPingData;
};
