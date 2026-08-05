import type { ChatMessage } from "./chatMessage";
import type { PlayState } from "./player";
import type { User } from "./user";

export const RoomCmdSetYtVideo = "room.cmd.set_yt_video";
export type RoomCmdSetYtVideoType = typeof RoomCmdSetYtVideo;
export type RoomCmdSetYtVideoData = {
  video_id: string;
};

export const RoomCmdPauseYtVideo = "room.cmd.pause_yt_video";
export type RoomCmdPauseYtVideoType = typeof RoomCmdPauseYtVideo;
export type RoomCmdPauseYtVideoData = {
  seconds_elapsed: number;
};

export const RoomCmdPlayYtVideo = "room.cmd.play_yt_video";
export type RoomCmdPlayYtVideoType = typeof RoomCmdPlayYtVideo;
export type RoomCmdPlayYtVideoData = {
  seconds_elapsed: number;
};

export const RoomCmdEndYtVideo = "room.cmd.end_yt_video";
export type RoomCmdEndYtVideoType = typeof RoomCmdEndYtVideo;
export type RoomCmdEndYtVideoData = {
  seconds_elapsed: number;
};

export const RoomCmdSeekYtVideo = "room.cmd.seek_yt_video";
export type RoomCmdSeekYtVideoType = typeof RoomCmdSeekYtVideo;
export type RoomCmdSeekYtVideoData = {
  second_to_seek_to: number;
};

export const RoomEventYtVideoSet = "room.event.yt_video_set";
export type RoomEventYtVideoSetType = typeof RoomEventYtVideoSet;
export type RoomEventYtVideoSetData = {
  video_id: string;
};

export const RoomEventYtVideoPaused = "room.event.yt_video_paused";
export type RoomEventYtVideoPausedType = typeof RoomEventYtVideoPaused;
export type RoomEvenYtVideoPausedData = {
  seconds_elapsed: number;
};

export const RoomEventYtVideoPlayed = "room.event.yt_video_played";
export type RoomEventYtVideoPlayedType = typeof RoomEventYtVideoPlayed;
export type RoomEventYtVideoPlayedData = {
  seconds_elapsed: number;
};

export const RoomEventYtVideoEnded = "room.event.yt_video_ended";
export type RoomEventYtVideoEndedType = typeof RoomEventYtVideoEnded;
export type RoomEventYtVideoEndedData = {
  seconds_elapsed: number;
};

export const RoomEventYtVideoSeeked = "room.event.yt_video_seeked";
export type RoomEventYtVideoSeekedType = typeof RoomEventYtVideoSeeked;
export type RoomEventYtVideoSeekedData = {
  second_to_seek_to: number;
};

export const RoomEventUsersUpdated = "room.event.users_updated";
export type RoomEventUsersUpdatedType = typeof RoomEventUsersUpdated;
export type RoomEventUsersUpdatedData = {
  users: User[];
};

export const RoomEventChatMessagesReceived = "room.event.chat_messages_received";
export type RoomEventChatMessagesReceivedType = typeof RoomEventChatMessagesReceived;
export type RoomEventChatMessagesReceivedData = {
  messages: ChatMessage[];
};

export const RoomQueryPlayerState = "room.query.player_state";
export type RoomQueryPlayerStateType = typeof RoomQueryPlayerState;
export type RoomQueryPlayerStateData = null;

export const RoomInfoPlayerState = "room.info.player_state";
export type RoomInfoPlayerStateType = typeof RoomInfoPlayerState;
export type RoomInfoPlayerStateData = {
  yt_video_id: string;
  play_state: PlayState;
  seconds_elapsed: number;
};

export type RoomOutgoing = {
  [RoomCmdSetYtVideo]: RoomCmdSetYtVideoData;
  [RoomCmdPlayYtVideo]: RoomCmdPlayYtVideoData;
  [RoomCmdPauseYtVideo]: RoomCmdPauseYtVideoData;
  [RoomCmdEndYtVideo]: RoomCmdEndYtVideoData;
  [RoomCmdSeekYtVideo]: RoomCmdSeekYtVideoData;
  [RoomInfoPlayerState]: RoomInfoPlayerStateData;
};

export type RoomIncoming = {
  [RoomEventYtVideoSet]: RoomEventYtVideoSetData;
  [RoomEventYtVideoPlayed]: RoomEventYtVideoPlayedData;
  [RoomEventYtVideoPaused]: RoomEvenYtVideoPausedData;
  [RoomEventYtVideoEnded]: RoomEventYtVideoEndedData;
  [RoomEventYtVideoSeeked]: RoomEventYtVideoSeekedData;
  [RoomEventUsersUpdated]: RoomEventUsersUpdatedData;
  [RoomEventChatMessagesReceived]: RoomEventChatMessagesReceivedData;
  [RoomInfoPlayerState]: RoomInfoPlayerStateData;
  [RoomQueryPlayerState]: RoomQueryPlayerStateData;
};
