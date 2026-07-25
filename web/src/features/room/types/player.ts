import type { YtInternalPlayer } from "./yt";

export interface Player {
  getPlayState: () => Promise<PlayState>;
  getSecondsElapsed: () => Promise<number>;
  playVideo: () => Promise<void>;
  pauseVideo: () => Promise<void>;
  endVideo: () => Promise<void>;
  seekVideoToBeginning: () => Promise<void>;
  seekTo: (secondToSeekTo: number) => Promise<void>;
}

export interface YtPlayer extends Player {
  getInternalPlayer: () => YtInternalPlayer | undefined;
}

export type PlayState = (typeof PlayState)[keyof typeof PlayState];

export const PlayState = {
  BUFFERING: "buffering",
  UNSTARTED: "unstarted",
  ENDED: "ended",
  PLAYING: "playing",
  PAUSED: "paused",
} as const;
