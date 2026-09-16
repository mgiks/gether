import { createStore } from "zustand/vanilla";
import { PlayState } from "../types/player";
import { useStore } from "zustand";
import { useShallow } from "zustand/shallow";

type PlayerStoreState = {
  videoId: string;
  playState: PlayState;
  secondsElapsed: number;
};

type PlayerStoreActions = {
  setVideoId: (nextVideoId: PlayerStoreState["videoId"]) => void;

  setPlayStatePlaying: (nextSecondsElapsed: PlayerStoreState["secondsElapsed"]) => void;
  setPlayStatePaused: (nextSecondsElapsed: PlayerStoreState["secondsElapsed"]) => void;
  setPlayStateEnded: (nextSecondsElapsed: PlayerStoreState["secondsElapsed"]) => void;
  setPlayStateUnstarted: () => void;
  setPlayStateBuffering: () => void;

  setSecondsElapsed: (nextSecondsElapsed: PlayerStoreState["secondsElapsed"]) => void;

  setPlayerState: (nextPlayerState: PlayerStoreState) => void;
  getPlayerState: () => PlayerStoreState;
  clearPlayerState: () => void;
};

type PlayerStore = PlayerStoreState & { actions: PlayerStoreActions };

export const exampleVideoId = "8HBDE-msUjw";

const playerStoreInitialState: PlayerStoreState = {
  videoId: exampleVideoId,
  playState: PlayState.UNSTARTED,
  secondsElapsed: 0,
};

export const playerStore = createStore<PlayerStore>()((set, get) => ({
  ...playerStoreInitialState,
  actions: {
    setVideoId: (nextVideoId) =>
      set(() => ({
        videoId: nextVideoId,
      })),
    setPlayStatePlaying: (nextSecondsElapsed) =>
      set(() => ({
        playState: PlayState.PLAYING,
        secondsElapsed: nextSecondsElapsed,
      })),
    setPlayStatePaused: (nextSecondsElapsed) =>
      set(() => ({
        playState: PlayState.PAUSED,
        secondsElapsed: nextSecondsElapsed,
      })),
    setPlayStateEnded: (nextSecondsElapsed) =>
      set(() => ({
        playState: PlayState.ENDED,
        secondsElapsed: nextSecondsElapsed,
      })),
    setPlayStateUnstarted: () =>
      set(() => ({
        playState: PlayState.UNSTARTED,
        secondsElapsed: 0,
      })),
    setPlayStateBuffering: () =>
      set(() => ({
        playState: PlayState.BUFFERING,
      })),
    setSecondsElapsed: (nextSecondsElapsed) =>
      set(() => ({
        secondsElapsed: nextSecondsElapsed,
      })),
    setPlayerState: (nextPlayerState) =>
      set(() => ({
        videoId: nextPlayerState.videoId,
        playState: nextPlayerState.playState,
        secondsElapsed: nextPlayerState.secondsElapsed,
      })),
    getPlayerState: () => {
      const { actions, ...playerState } = get();
      return playerState;
    },
    clearPlayerState: () => {
      set(() => playerStoreInitialState);
    },
  },
}));

export const useVideoId = () => useStore(playerStore, (state) => state.videoId);

export const usePlayerState = () =>
  useStore(
    playerStore,
    useShallow((playerStore) => {
      const { actions, ...playerState } = playerStore;
      return playerState;
    }),
  );

export const playerActions = () => playerStore.getState().actions;
