import YouTube from "react-youtube";
import { useVideoId } from "../stores/playerStore.ts";
import { useYtPlayerHandlers } from "../hooks/useYtPlayerHandlers.ts";
import { useRef } from "react";
import { useYtPlayerSync } from "../hooks/useYtPlayerSync.ts";

export type YtPlayerProps = {
  shown: boolean;
};

function YtPlayer({ shown }: YtPlayerProps) {
  const ref = useRef<YouTube | null>(null);
  const videoId = useVideoId();

  useYtPlayerSync(ref);
  const { onStateChange, onPlay, onPause, onEnd } = useYtPlayerHandlers(ref);

  if (!shown) {
    return null;
  }

  return (
    <YouTube
      ref={ref}
      videoId={videoId}
      onStateChange={onStateChange}
      onPlay={onPlay}
      onPause={onPause}
      onEnd={onEnd}
    />
  );
}

export default YtPlayer;
