export type PlayState = (typeof PlayState)[keyof typeof PlayState];

export const PlayState = {
  UNSTARTED: "unstarted",
  ENDED: "ended",
  PLAYING: "playing",
  PAUSED: "paused",
} as const;
