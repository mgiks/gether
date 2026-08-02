import { BACKEND_WS_URL } from "../../../consts";
import {
  RoomEventYtVideoSet,
  RoomEventYtVideoPaused,
  RoomEventYtVideoSeeked,
  RoomCmdSetYtVideo,
  RoomEventYtVideoPlayed,
  RoomEventUsersUpdated,
  RoomQueryPlayerState,
  RoomInfoPlayerState,
  RoomEventYtVideoEnded,
  RoomEventChatMessageReceived,
} from "../types/contracts";
import type { WsMsgIncoming, WsMsgOutgoing } from "../types/ws";
import { playerActions } from "../stores/playerStore";
import { usersActions } from "../stores/usersStore";
import { chatActions } from "../stores/chatStore";
import type { ChatMessage } from "../types/chatMessage";

const ROOMS_WS_ENDPOINT = "/rooms/";
export const exampleVideoId = "8HBDE-msUjw";

export function connectToRoomWs(roomId: string, userName: string, entryToken: string) {
  const conn = new WebSocket(
    `${BACKEND_WS_URL}${ROOMS_WS_ENDPOINT}${roomId}?user_name=${userName}&entry_token=${entryToken}`,
  );

  conn.addEventListener("open", () => {
    const msg: WsMsgOutgoing = {
      type: RoomCmdSetYtVideo,
      data: {
        video_id: exampleVideoId,
      },
    };
    conn.send(JSON.stringify(msg));
  });

  const {
    setVideoId,
    setPlayStatePlaying,
    setPlayStatePaused,
    setPlayStateEnded,
    setSecondsElapsed,
    setPlayerState,
    getPlayerState,
  } = playerActions();

  const { setUsers } = usersActions();
  const { setMessages } = chatActions();

  conn.addEventListener("message", async (ev) => {
    const msg = JSON.parse(ev.data) as WsMsgIncoming;
    console.log(msg);

    switch (msg.type) {
      case RoomEventYtVideoSet:
        setVideoId(msg.data.video_id);
        break;
      case RoomEventYtVideoPlayed:
        setPlayStatePlaying(msg.data.seconds_elapsed);
        break;
      case RoomEventYtVideoPaused:
        setPlayStatePaused(msg.data.seconds_elapsed);
        break;
      case RoomEventYtVideoEnded:
        setPlayStateEnded(msg.data.seconds_elapsed);
        break;
      case RoomEventYtVideoSeeked:
        setSecondsElapsed(msg.data.second_to_seek_to);
        break;
      case RoomEventUsersUpdated:
        setUsers(msg.data.users);
        break;
      case RoomQueryPlayerState:
        const state = getPlayerState();
        const msgOut: WsMsgOutgoing = {
          type: "room.info.player_state",
          data: {
            yt_video_id: state.videoId,
            play_state: state.playState,
            seconds_elapsed: state.secondsElapsed,
          },
        };
        conn.send(JSON.stringify(msgOut));
        break;
      case RoomInfoPlayerState:
        setPlayerState({
          videoId: msg.data.yt_video_id,
          playState: msg.data.play_state,
          secondsElapsed: msg.data.seconds_elapsed,
        });
        break;
      case RoomEventChatMessageReceived:
        const chatMessage: ChatMessage = {
          username: "random",
          message: msg.data.message,
        };
        setMessages((currentMessages) => [...currentMessages, chatMessage]);
        break;
    }
  });

  return conn;
}
