import ReactPlayer from "react-player";
import { useVideoId } from "../stores/playerStore";

function Player() {
  const videoId = useVideoId();
  return <ReactPlayer src={"https://www.youtube.com/watch?v=" + videoId} controls={true} />;
}

export default Player;
