import { useEffect, useRef } from "react";
import { PlayState, type Player } from "../types/player";
import { usePlayerState } from "../stores/playerStore";

export function usePlayerSync(player: Player) {
  const startedPlayingAtInMillisecondsRef = useRef<DOMHighResTimeStamp>(-1);
  const state = usePlayerState();
  const synchState = async () => {
    const playState = await player.getPlayState();

    if (playState !== state.playState) {
      switch (state.playState) {
        case PlayState.PLAYING:
          player.playVideo();
          break;
        case PlayState.PAUSED:
          player.pauseVideo();
          break;
        case PlayState.ENDED:
          player.endVideo();
          break;
        case PlayState.UNSTARTED:
          break;
        default:
          break;
      }
    }

    let secondsElapsed = state.secondsElapsed;

    if (secondsElapsed === -1) {
      return;
    }

    if (state.playState === PlayState.PLAYING) {
      const startedPlayingAtInSeconds = startedPlayingAtInMillisecondsRef.current / 1000;
      const currentlyPlayingAtInSeconds = performance.now() / 1000;

      secondsElapsed += currentlyPlayingAtInSeconds - startedPlayingAtInSeconds;
    }

    if (state.playState !== PlayState.ENDED) {
      const playerSecondsElapsed = await player.getSecondsElapsed();

      const timeDiffInSeconds = Math.abs(secondsElapsed - playerSecondsElapsed);
      // console.log(timeDiffInSeconds);

      if (timeDiffInSeconds > 0.5) {
        player.seekTo(secondsElapsed);
      }
    } else {
      player.endVideo();
    }
  };

  useEffect(() => {
    switch (state.playState) {
      case PlayState.PLAYING:
        player.playVideo();
        startedPlayingAtInMillisecondsRef.current = performance.now();
        break;
      case PlayState.PAUSED:
        player.pauseVideo();
        startedPlayingAtInMillisecondsRef.current = -1;
        break;
      case PlayState.ENDED:
        player.endVideo();
        startedPlayingAtInMillisecondsRef.current = -1;
        break;
      case PlayState.UNSTARTED:
        player.seekVideoToBeginning();
        startedPlayingAtInMillisecondsRef.current = -1;
        break;
      default:
        startedPlayingAtInMillisecondsRef.current = -1;
        break;
    }

    let intervalId = -1;

    if (state.playState !== PlayState.BUFFERING) {
      player.seekTo(state.secondsElapsed);
      intervalId = setInterval(synchState, 1000);
    }

    return () => {
      clearInterval(intervalId);
    };
  }, [state]);
}
