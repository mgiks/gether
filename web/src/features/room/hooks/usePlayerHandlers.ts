import { PlayState } from "../types/player";
import type { VideoElement } from "../types/videoElement";
import { usePlayerActions } from "./usePlayerActions";

export function usePlayerHandlers(ref: React.RefObject<VideoElement>) {
  const { play, pause, end, seek, wait } = usePlayerActions();

  const onBuffering = () => {
    ref.current.playState = PlayState.BUFFERING;
    console.log(ref.current.playState);

    wait();
  };

  const onPlay: React.ReactEventHandler<HTMLVideoElement> = (ev) => {
    ref.current.playState = PlayState.PLAYING;

    console.log(ref.current.playState);
    play(ev.currentTarget.currentTime);
  };

  const onPause: React.ReactEventHandler<HTMLVideoElement> = (ev) => {
    ref.current.playState = PlayState.PAUSED;

    console.log(ref.current.playState);
    pause(ev.currentTarget.currentTime);
  };

  const onEnded: React.ReactEventHandler<HTMLVideoElement> = (ev) => {
    ref.current.playState = PlayState.ENDED;

    console.log(ref.current.playState);
    end(ev.currentTarget.duration);
  };

  const onSeeked: React.ReactEventHandler<HTMLVideoElement> = () => {
    seek(ref.current.currentTime);
  };

  return { onPlay, onPause, onEnded, onSeeked, onBuffering };
}
