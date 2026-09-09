import { usePlayerActions } from "./usePlayerActions";

export function usePlayerHandlers(ref: React.RefObject<HTMLVideoElement | null>) {
  const { play, pause, end, seek, wait } = usePlayerActions();

  const onBuffering = () => {
    wait();
  };

  const onPlay: React.ReactEventHandler<HTMLVideoElement> = (ev) => {
    play(ev.currentTarget.currentTime);
  };

  const onPause: React.ReactEventHandler<HTMLVideoElement> = (ev) => {
    pause(ev.currentTarget.currentTime);
  };

  const onEnded: React.ReactEventHandler<HTMLVideoElement> = (ev) => {
    end(ev.currentTarget.duration);
  };

  const onSeeked: React.ReactEventHandler<HTMLVideoElement> = () => {
    seek(ref.current?.currentTime || -1);
  };

  return { onPlay, onPause, onEnded, onSeeked, onBuffering };
}
