import YouTube from "react-youtube"

type RoomPlayer = {
  videoId: string,
}

function RoomPlayer({ videoId }: RoomPlayer) {
  return <YouTube videoId={videoId} />
}

export default RoomPlayer
