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
  setPlayState: (nextPlayState: PlayState) => void;
  setSecondsElapsed: (nextSecondsElapsed: PlayerStoreState["secondsElapsed"]) => void;
  setPlayerState: (nextPlayerState: PlayerStoreState) => void;
  getPlayerState: () => PlayerStoreState;
};

type PlayerStore = PlayerStoreState & { actions: PlayerStoreActions };

export const playerStore = createStore<PlayerStore>()((set, get) => ({
  videoId: "jNQXAC9IVRw",
  playState: PlayState.UNSTARTED,
  secondsElapsed: -1,
  actions: {
    setVideoId: (nextVideoId) =>
      set(() => ({
        videoId: nextVideoId,
      })),
    setPlayState: (nextPlayState) =>
      set(() => ({
        playState: nextPlayState,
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
