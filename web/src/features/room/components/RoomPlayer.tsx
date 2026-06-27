import YouTube, { type YouTubeEvent } from "react-youtube"

export type RoomYtPlayerProps = {
  ref: React.RefObject<YouTube | null>,
  videoId: string,
  onPlay?: (event: YouTubeEvent<number>) => void,
}

function RoomYtPlayer({ ref, videoId, onPlay }: RoomYtPlayerProps) {
  return <YouTube ref={ref} videoId={videoId} onPlay={onPlay} />
}

export default RoomYtPlayer
