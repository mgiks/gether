export type YtInternalPlayer = {
  playVideo: () => void;
  pauseVideo: () => void;
  stopVideo: () => void;
  getDuration: () => Promise<Number>;
  seekTo: (seconds: Number, allowSeekAhead: Boolean) => void;
  getCurrentTime: () => Promise<Number>;
  getPlayerState: () => Promise<Number>;
};
