import YouTube from "react-youtube"
import type { PlayerOnPause, PlayerOnPlay } from "../types/types"

export type RoomYtPlayerProps = {
  ref: React.RefObject<YouTube | null>,
  videoId: string,
  onPlay: PlayerOnPlay,
  onPause: PlayerOnPause,
}

function RoomYtPlayer({ ref, videoId, onPlay, onPause }: RoomYtPlayerProps) {
  return (
    <YouTube
      ref={ref}
      videoId={videoId}
      onPlay={(ev) => {
        onPlay(ev.target.getCurrentTime() as number)
      }}
      onPause={(ev) => {
        onPause(ev.target.getCurrentTime() as number)
      }}
    />
  )
}

export default RoomYtPlayer
