import { useWs } from "./useWs.ts";
import {
  RoomCmdEndYtVideo,
  RoomCmdPauseYtVideo,
  RoomCmdPlayYtVideo,
  RoomCmdSeekYtVideo,
  RoomCmdSetYtVideo,
} from "../types/contracts.ts";
import { useRef } from "react";
import { useDebounce } from "../../../hooks/useDebounce.ts";
import { PlayState } from "../types/player.ts";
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
    setVideoId,
  } = playerActions();

  const { sendWsMsg } = useWs();
  const { debounce } = useDebounce(1000);

  const seekIntervalIdRef = useRef(-1);
  const playerLastTimeInSecondsRef = useRef(0);

  const setVideo = async (videoId: string) => {
    if (user?.role !== "owner") {
      return;
    }

    sendWsMsg({
      type: RoomCmdSetYtVideo,
      data: { video_id: videoId },
    });

    sendWsMsg({
      type: RoomCmdPauseYtVideo,
      data: { seconds_elapsed: 0 },
    });

    setVideoId(videoId);
  };

  const play = async (secondsElapsed: number) => {
    if (secondsElapsed === -1) {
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
    if (secondToSeekTo === -1) {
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
    if (secondsElapsed === -1) {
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
    if (secondsElapsed === -1) {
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

  const changePlayState = async (
    playState: PlayState,
    getCurrentSecondsElapsed: () => Promise<number>,
  ) => {
    clearInterval(seekIntervalIdRef.current);

    if (user?.role === "owner") {
      setPlayStateBuffering();
    }

    if (playState === PlayState.PAUSED) {
      playerLastTimeInSecondsRef.current = await getCurrentSecondsElapsed();
      seekIntervalIdRef.current = setInterval(() => checkSeeked(getCurrentSecondsElapsed), 400);
    }
  };

  const checkSeeked = async (getCurrentSecondsElapsed: () => Promise<number>) => {
    const playerCurrentTimeInSeconds = await getCurrentSecondsElapsed();
    const playerLastTimeInSeconds = playerLastTimeInSecondsRef.current;

    if (playerCurrentTimeInSeconds !== playerLastTimeInSeconds) {
      setSecondsElapsed(playerCurrentTimeInSeconds);
      debounce(() =>
        sendWsMsg({
          type: RoomCmdSeekYtVideo,
          data: { second_to_seek_to: playerCurrentTimeInSeconds },
        }),
      );
      playerLastTimeInSecondsRef.current = playerCurrentTimeInSeconds;
    }
  };

  return { play, pause, end, changePlayState, seek, setVideo, wait };
}
