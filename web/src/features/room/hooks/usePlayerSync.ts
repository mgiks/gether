import { useEffect, useRef } from "react";
import { PlayState, type Player } from "../types/player";
import { usePlayerState } from "../stores/playerStore";

export function usePlayerSync(player: Player) {
  const state = usePlayerState();
  const startedToPlayAtRef = useRef<DOMHighResTimeStamp | null>(null);

  const syncPlayState = async () => {
    const playState = await player.getPlayState();

    if (playState !== state.playState) {
      switch (state.playState) {
        case PlayState.PLAYING:
          return player.playVideo();
        case PlayState.PAUSED:
          return player.pauseVideo();
        case PlayState.ENDED:
          return player.endVideo();
        case PlayState.UNSTARTED:
          return player.seekTo(0);
        default:
          break;
      }
    }
  };

  const syncSecondsElapsed = async () => {
    const expectedSecondsElapsed = getExpectedSeconds();
    const actualSecondsElapsed = await player.getSecondsElapsed();

    const diffInSeconds = Math.abs(expectedSecondsElapsed - actualSecondsElapsed);

    if (diffInSeconds > 0.3) {
      player.seekTo(expectedSecondsElapsed);
    }
  };

  const getExpectedSeconds = () => {
    const startedToPlayAt = startedToPlayAtRef.current;

    if (startedToPlayAt === null) {
      return state.secondsElapsed;
    }

    const diffInSeconds = (performance.now() - startedToPlayAt) / 1000;
    return state.secondsElapsed + diffInSeconds;
  };

  const sync = async () => {
    const playState = await player.getPlayState();

    if (playState === PlayState.BUFFERING) {
      return;
    }

    await syncPlayState();
    await syncSecondsElapsed();
  };

  useEffect(() => {
    startedToPlayAtRef.current = state.playState === PlayState.PLAYING ? performance.now() : null;

    sync();

    const intervalId = setInterval(sync, 1000);

    return () => clearInterval(intervalId);
  }, [state]);
}
