import type YouTube from "react-youtube";
import { PlayState } from "../types/player";
import { usePlayerActions } from "./usePlayerActions";

export function useYtPlayerHandlers(ref: React.RefObject<YouTube | null>) {
  const { play, pause, end, changePlayState } = usePlayerActions();

  const onPlay = async () => {
    play(await getSecondsElapsed());
  };

  const onPause = async () => {
    pause(await getSecondsElapsed());
  };

  const onEnd = async () => {
    end(await getSecondsElapsed());
  };

  const onStateChange = async () => {
    const state = await getCurrentPlayState();
    changePlayState(state, getSecondsElapsed);
    console.log("state:", state);
  };

  const getSecondsElapsed = async () => {
    return (await ref.current?.getInternalPlayer().getCurrentTime()) as number;
  };

  const getCurrentPlayState = async () => {
    const playState = (await ref.current?.getInternalPlayer().getPlayerState()) as number;
    switch (playState) {
      case -1:
      case 5:
        return PlayState.UNSTARTED;
      case 0:
        return PlayState.ENDED;
      case 1:
        return PlayState.PLAYING;
      case 2:
        return PlayState.PAUSED;
      case 3:
        return PlayState.BUFFERING;
      default:
        return PlayState.UNSTARTED;
    }
  };

  return { onPlay, onPause, onEnd, onStateChange };
}
