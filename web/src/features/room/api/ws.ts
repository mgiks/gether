import { BACKEND_WS_URL } from "../../../consts";
import {
  RoomEventYtVideoSet,
  RoomEventYtVideoPaused,
  RoomEventYtVideoSeeked,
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
import type { WsConn, WsMsgIncoming, WsMsgOutgoing } from "../types/ws";
import { playerActions } from "../stores/playerStore";
import { userActions } from "../stores/userStore";
import { chatActions } from "../stores/chatStore";

const ROOMS_WS_ENDPOINT = "/rooms/";

export function connectToRoomWs(
  roomId: string,
  userName: string,
  getEntryToken: (roomId: string) => Promise<string>,
) {
  const wsConn: WsConn = {
    intentionalDisconnect: false,
    conn: null,
    async connect() {
      this.conn = new WebSocket(
        `${BACKEND_WS_URL}${ROOMS_WS_ENDPOINT}${roomId}?user_name=${userName}&entry_token=${await getEntryToken(roomId)}`,
      );

      this.conn.addEventListener("message", (ev) => {
        const msg = JSON.parse(ev.data) as WsMsgIncoming;
        console.log(msg);

        const {
          setVideoId,
          setPlayStatePlaying,
          setPlayStatePaused,
          setPlayStateEnded,
          setPlayStateUnstarted,
          setSecondsElapsed,
          setPlayerState,
          getPlayerState,
        } = playerActions();
        const { setUsers } = userActions();
        const { setMessages } = chatActions();

        switch (msg.type) {
          case RoomEventYtVideoSet:
            setVideoId(msg.data.video_id);
            setPlayStateUnstarted();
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
            this.conn?.send(JSON.stringify(msgOut));
            break;
          }
          case RoomRequestPing: {
            const msgOut: WsMsgOutgoing = {
              type: RoomResponsePong,
              data: msg.data,
            };
            this.conn?.send(JSON.stringify(msgOut));
            break;
          }
        }
      });

      this.conn.addEventListener("close", () => {
        if (wsConn.intentionalDisconnect) {
          return;
        }
        setTimeout(() => {
          this.connect();
          console.log("RECONNECCCCTTINGG");
        }, 1000);
      });
    },
  };

  wsConn.connect();

  return wsConn;
}
