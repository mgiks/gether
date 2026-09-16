import { useWs } from "./useWs.ts";
import {
  RoomCmdEndYtVideo,
  RoomCmdPauseYtVideo,
  RoomCmdPlayYtVideo,
  RoomCmdSeekYtVideo,
  RoomCmdSetYtVideo,
} from "../types/contracts.ts";
import { useUsers } from "../stores/userStore.ts";
import { useUserId } from "../../auth/stores/authStore.ts";
import { playerActions } from "../stores/playerStore.ts";

export function usePlayerActions() {
  const users = useUsers();
  const userId = useUserId();
  const user = users.find((user) => user.id === userId);
  const {
    setPlayStatePlaying,
    setPlayStatePaused,
    setPlayStateEnded,
    setPlayStateBuffering,
    setSecondsElapsed,
    setPlayStateUnstarted,
    setVideoId,
  } = playerActions();

  const { sendWsMsg } = useWs();

  const setVideo = async (videoId: string) => {
    if (user?.role !== "owner") {
      return;
    }

    sendWsMsg({
      type: RoomCmdSetYtVideo,
      data: { video_id: videoId },
    });

    setVideoId(videoId);
    setPlayStateUnstarted();
  };

  const play = async (secondsElapsed: number) => {
    if (secondsElapsed < 0) {
      return;
    }
    if (user?.role === "owner") {
      setPlayStatePlaying(secondsElapsed);
    }
    sendWsMsg({
      type: RoomCmdPlayYtVideo,
      data: { seconds_elapsed: secondsElapsed },
    });
  };

  const seek = async (secondToSeekTo: number) => {
    if (secondToSeekTo < 0) {
      return;
    }
    if (user?.role === "owner") {
      setSecondsElapsed(secondToSeekTo);
    }
    sendWsMsg({
      type: RoomCmdSeekYtVideo,
      data: { second_to_seek_to: secondToSeekTo },
    });
  };

  const pause = async (secondsElapsed: number) => {
    if (secondsElapsed < 0) {
      return;
    }
    if (user?.role === "owner") {
      setPlayStatePaused(secondsElapsed);
    }
    sendWsMsg({
      type: RoomCmdPauseYtVideo,
      data: { seconds_elapsed: secondsElapsed },
    });
  };

  const end = async (secondsElapsed: number) => {
    if (secondsElapsed < 0) {
      return;
    }
    if (user?.role === "owner") {
      setPlayStateEnded(secondsElapsed);
    }
    sendWsMsg({
      type: RoomCmdEndYtVideo,
      data: { seconds_elapsed: secondsElapsed },
    });
  };

  const wait = async () => {
    if (user?.role === "owner") {
      setPlayStateBuffering();
    }
  };

  return { play, pause, end, seek, setVideo, wait };
}
