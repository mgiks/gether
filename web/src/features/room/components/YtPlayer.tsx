import YouTube from "react-youtube";
import { useVideoId } from "../stores/playerStore.ts";
import { useYtPlayerHandlers } from "../hooks/useYtPlayerHandlers.ts";

export type YtPlayerProps = {
  ref: React.RefObject<YouTube | null>;
  shown: boolean;
};

function YtPlayer({ ref, shown }: YtPlayerProps) {
  const videoId = useVideoId();
  const { onStateChange, onPlay, onPause, onEnd } = useYtPlayerHandlers(ref);

  return (
    shown && (
      <YouTube
        ref={ref}
        videoId={videoId}
        onStateChange={onStateChange}
        onPlay={onPlay}
        onPause={onPause}
        onEnd={onEnd}
      />
    )
  );
}

export default YtPlayer;
