import { BACKEND_WS_URL } from "../../../consts";
import {
  RoomEventYtVideoSet,
  RoomEventYtVideoPaused,
  RoomEventYtVideoSeeked,
  RoomCmdSetYtVideo,
  RoomEventYtVideoPlayed,
  RoomEventUsersUpdated,
  RoomEventYtVideoEnded,
  RoomEventChatMessagesReceived,
  RoomRequestPlayerState,
  RoomResponsePlayerState,
  RoomEventPlayerStateChanged,
  RoomRequestPing,
  RoomResponsePong,
} from "../types/contracts";
import type { WsMsgIncoming, WsMsgOutgoing } from "../types/ws";
import { playerActions } from "../stores/playerStore";
import { usersActions } from "../stores/userStore";
import { chatActions } from "../stores/chatStore";

const ROOMS_WS_ENDPOINT = "/rooms/";
// TODO: figure out a cleaner way of managing this example video id
// i.e. prevent unnecessary sending of this id to the server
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
      case RoomEventChatMessagesReceived:
        setMessages((currentMessages) => [...currentMessages, ...msg.data.messages]);
        break;
      case RoomEventPlayerStateChanged:
        setPlayerState({
          videoId: msg.data.yt_video_id,
          playState: msg.data.play_state,
          secondsElapsed: msg.data.seconds_elapsed,
        });
        break;
      case RoomRequestPlayerState: {
        const state = getPlayerState();
        const msgOut: WsMsgOutgoing = {
          type: RoomResponsePlayerState,
          data: {
            yt_video_id: state.videoId,
            play_state: state.playState,
            seconds_elapsed: state.secondsElapsed,
          },
        };
        conn.send(JSON.stringify(msgOut));
        break;
      }
      case RoomRequestPing: {
        const msgOut: WsMsgOutgoing = {
          type: RoomResponsePong,
          data: msg.data,
        };
        conn.send(JSON.stringify(msgOut));
        break;
      }
    }
  });

  return conn;
}
