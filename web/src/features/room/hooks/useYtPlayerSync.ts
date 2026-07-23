import { useEffect, useRef } from "react";
import { PlayState } from "../types/player";
import { usePlayerState } from "../stores/playerStore";
import type YouTube from "react-youtube";

export function useYtPlayerSync(ref: React.RefObject<YouTube | null>) {
  const startedPlayingAtInMillisecondsRef = useRef<DOMHighResTimeStamp>(-1);
  const state = usePlayerState();

  useEffect(() => {
    let intervalId = -1;

    const synchState = async () => {
      switch (state.playState) {
        case PlayState.PLAYING:
          startedPlayingAtInMillisecondsRef.current = performance.now();
          ref.current?.getInternalPlayer().playVideo();
          ref.current?.getInternalPlayer().seekTo(state.secondsElapsed);
          break;

        case PlayState.PAUSED:
          startedPlayingAtInMillisecondsRef.current = -1;
          ref.current?.getInternalPlayer().pauseVideo();
          ref.current?.getInternalPlayer().seekTo(state.secondsElapsed);
          break;

        case PlayState.ENDED:
          startedPlayingAtInMillisecondsRef.current = -1;
          ref.current?.getInternalPlayer().stopVideo();
          break;

        default:
          break;
      }

      if (state.playState !== PlayState.UNSTARTED) {
        await ref.current?.getInternalPlayer().seekTo(state.secondsElapsed);
      }

      intervalId = setInterval(async () => {
        switch (state.playState) {
          case PlayState.PLAYING:
            ref.current?.getInternalPlayer().playVideo();
            break;
          case PlayState.UNSTARTED:
          case PlayState.PAUSED:
            ref.current?.getInternalPlayer().pauseVideo();
            break;
          case PlayState.ENDED:
            ref.current?.getInternalPlayer().stopVideo();
            break;
          default:
            ref.current?.getInternalPlayer().pauseVideo();
            break;
        }

        let secondsElapsed = state.secondsElapsed;

        if (state.playState === PlayState.PLAYING) {
          const startedPlayingAtInSeconds = startedPlayingAtInMillisecondsRef.current / 1000;
          const currentlyPlayingAtInSeconds = performance.now() / 1000;

          secondsElapsed =
            secondsElapsed + (currentlyPlayingAtInSeconds - startedPlayingAtInSeconds);
        }

        if (secondsElapsed === -1) {
          return;
        }

        if (state.playState !== PlayState.ENDED) {
          const timeDiffInSeconds = Math.abs(
            secondsElapsed - (await ref.current?.getInternalPlayer().getCurrentTime()),
          );
          if (timeDiffInSeconds > 0.3) {
            ref.current?.getInternalPlayer().seekTo(secondsElapsed);
          }
        } else {
          ref.current?.getInternalPlayer().stopVideo();
        }
      }, 1000);
    };

    synchState();

    return () => {
      clearInterval(intervalId);
    };
  }, [state]);
}
