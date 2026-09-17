import type React from "react";
import { PlayState } from "../types/player";
import type { VideoElement } from "../types/videoElement";
import { usePlayerActions } from "./usePlayerActions";

export function usePlayerHandlers(ref: React.RefObject<VideoElement>) {
  const { play, pause, end, seek, wait } = usePlayerActions();

  const onBuffering = () => {
    ref.current.playState = PlayState.BUFFERING;
    wait();
  };

  const onPlay: React.ReactEventHandler<HTMLVideoElement> = (ev) => {
    ref.current.playState = PlayState.PLAYING;
    play(ev.currentTarget.currentTime);
  };

  const onPause: React.ReactEventHandler<HTMLVideoElement> = (ev) => {
    ref.current.playState = PlayState.PAUSED;
    pause(ev.currentTarget.currentTime);
  };

  const onEnded: React.ReactEventHandler<HTMLVideoElement> = (ev) => {
    ref.current.playState = PlayState.ENDED;
    end(ev.currentTarget.duration);
  };

  const onSeeked: React.ReactEventHandler<HTMLVideoElement> = () => {
    seek(ref.current.currentTime);
  };

  return { onPlay, onPause, onEnded, onSeeked, onBuffering };
}
