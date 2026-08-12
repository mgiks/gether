import { createStore } from "zustand/vanilla";
import { useStore } from "zustand";
import type { User } from "../types/user";

type UserStoreState = {
  users: User[];
};

type UserStoreActions = {
  setUsers: (nextUsers: User[]) => void;
  clearUserState: () => void;
};

type UserStore = UserStoreState & { actions: UserStoreActions };

const userStoreInitialState: UserStoreState = {
  users: [],
};

export const userStore = createStore<UserStore>()((set) => ({
  ...userStoreInitialState,
  actions: {
    setUsers: (nextUsers) =>
      set(() => ({
        users: nextUsers,
      })),
    clearUserState: () => {
      set(() => userStoreInitialState);
    },
  },
}));

export const useUsers = () => useStore(userStore, (state) => state.users);

export const userActions = () => userStore.getState().actions;
