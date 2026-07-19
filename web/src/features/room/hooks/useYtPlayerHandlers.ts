import type { YouTubeEvent } from "react-youtube";
import { useWs } from "./useWs.ts";
import {
  RoomCmdEndYtVideo,
  RoomCmdPauseYtVideo,
  RoomCmdPlayYtVideo,
  RoomCmdSeekYtVideo,
} from "../types/contracts.ts";
import { useRef } from "react";
import { useDebounce } from "./useDebouncer.ts";
import type YouTube from "react-youtube";

export function useYtPlayerHandlers(ref: React.RefObject<YouTube | null>) {
  const { sendWsMsg } = useWs();
  const debounce = useDebounce(1000);

  const seekIntervalIdRef = useRef(-1);
  const playerLastTimeInSecondsRef = useRef(0);

  const onPlay = async (ev: YouTubeEvent<number>) => {
    const secondsElapsed = (await ev.target.getCurrentTime()) as number;
    sendWsMsg({
      type: RoomCmdPlayYtVideo,
      data: { seconds_elapsed: secondsElapsed },
    });
  };

  const onPause = async (ev: YouTubeEvent<number>) => {
    const secondsElapsed = (await ev.target.getCurrentTime()) as number;
    sendWsMsg({
      type: RoomCmdPauseYtVideo,
      data: { seconds_elapsed: secondsElapsed },
    });
  };

  const onEnd = async (ev: YouTubeEvent<number>) => {
    const secondsElapsed = (await ev.target.getCurrentTime()) as number;
    sendWsMsg({
      type: RoomCmdEndYtVideo,
      data: { seconds_elapsed: secondsElapsed },
    });
  };

  const onStateChange = async (ev: YouTubeEvent<number>) => {
    clearInterval(seekIntervalIdRef.current);

    if (ev.data === 2) {
      playerLastTimeInSecondsRef.current = ev.target.getCurrentTime() as number;
      seekIntervalIdRef.current = setInterval(checkSeeked, 400);
    }
  };

  const checkSeeked = async () => {
    if (!ref.current) {
      return;
    }

    const player = ref.current.getInternalPlayer();

    const playerCurrentTimeInSeconds = player.getCurrentTime() as number;
    const playerLastTimeInSeconds = playerLastTimeInSecondsRef.current;

    if (playerCurrentTimeInSeconds !== playerLastTimeInSeconds) {
      debounce(() =>
        sendWsMsg({
          type: RoomCmdSeekYtVideo,
          data: { second_to_seek_to: playerCurrentTimeInSeconds },
        }),
      );
      playerLastTimeInSecondsRef.current = playerCurrentTimeInSeconds;
    }
  };

  return { onStateChange, onPlay, onPause, onEnd };
}
