import { useEffect, useRef } from "react";
import { PlayState, type Player } from "../types/player";
import { usePlayerState } from "../stores/playerStore";

export function usePlayerSync(player: Player) {
  const state = usePlayerState();
  const startedToPlayAtRef = useRef<DOMHighResTimeStamp>(-1);

  const syncPlayState = async () => {
    const playState = await player.getPlayState();

    if (playState !== state.playState) {
      switch (state.playState) {
        case PlayState.PLAYING:
          player.playVideo();
          startedToPlayAtRef.current = performance.now();
          break;
        case PlayState.PAUSED:
          player.pauseVideo();
          startedToPlayAtRef.current = -1;
          break;
        case PlayState.ENDED:
          player.endVideo();
          startedToPlayAtRef.current = -1;
          break;
        default:
          break;
      }
    }
  };

  const syncSecondsElapsed = async () => {
    if (state.playState === PlayState.ENDED) {
      player.endVideo();
      return;
    }

    let stateSecondsElapsed = state.secondsElapsed;
    if (stateSecondsElapsed === -1) {
      return;
    }

    if (state.playState === PlayState.PLAYING) {
      stateSecondsElapsed += getSecondsDiff();
    }

    const playerSecondsElapsed = await player.getSecondsElapsed();
    const timeDiffInSeconds = Math.abs(stateSecondsElapsed - playerSecondsElapsed);
    if (timeDiffInSeconds > 0.5) {
      player.seekTo(stateSecondsElapsed);
    }
  };

  const getSecondsDiff = () => {
    const startedToPlayAtInSeconds = startedToPlayAtRef.current / 1000;
    const currentlyPlayingAtInSeconds = performance.now() / 1000;

    return currentlyPlayingAtInSeconds - startedToPlayAtInSeconds;
  };

  const syncState = async () => {
    if (state.playState === PlayState.BUFFERING) {
      return;
    }
    syncPlayState().then(() => syncSecondsElapsed());
  };

  useEffect(() => {
    syncState();

    let intervalId = setInterval(syncState, 1000);

    return () => {
      clearInterval(intervalId);
    };
  }, [state]);
}
