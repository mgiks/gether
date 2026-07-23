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
} from "../types/contracts";
import type { WsMsgIncoming, WsMsgOutgoing } from "../types/ws";
import { PlayState } from "../types/player";
import { playerActions } from "../stores/playerStore";
import { usersActions } from "../stores/usersStore";

const ROOMS_WS_ENDPOINT = "/rooms/";

export function connectToRoomWs(roomId: string, userName: string, entryToken: string) {
  const conn = new WebSocket(
    `${BACKEND_WS_URL}${ROOMS_WS_ENDPOINT}${roomId}?user_name=${userName}&entry_token=${entryToken}`,
  );

  conn.addEventListener("open", () => {
    const msg: WsMsgOutgoing = {
      type: RoomCmdSetYtVideo,
      data: {
        video_id: "jNQXAC9IVRw",
      },
    };
    conn.send(JSON.stringify(msg));
  });

  const { setVideoId, setPlayState, setSecondsElapsed, setPlayerState, getPlayerState } =
    playerActions();

  const { setUsers } = usersActions();

  conn.addEventListener("message", async (ev) => {
    const msg = JSON.parse(ev.data) as WsMsgIncoming;
    console.log(msg);

    switch (msg.type) {
      case RoomEventYtVideoSet:
        setVideoId(msg.data.video_id);
        break;
      case RoomEventYtVideoPlayed:
        setPlayState(PlayState.PLAYING);
        setSecondsElapsed(msg.data.seconds_elapsed);
        break;
      case RoomEventYtVideoPaused:
        setPlayState(PlayState.PAUSED);
        setSecondsElapsed(msg.data.seconds_elapsed);
        break;
      case RoomEventYtVideoEnded:
        setPlayState(PlayState.ENDED);
        setSecondsElapsed(msg.data.seconds_elapsed);
        break;
      case RoomEventYtVideoSeeked:
        setSecondsElapsed(msg.data.second_to_seek_to);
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
      case RoomEventUsersUpdated:
        setUsers(msg.data.users);
        break;
    }
  });

  return conn;
}
