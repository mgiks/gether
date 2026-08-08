import { createStore } from "zustand/vanilla";
import { useStore } from "zustand";
import type { User } from "../types/user";

type UserStoreState = {
  users: User[];
};

type UserStoreActions = {
  setUsers: (nextUsers: User[]) => void;
};

type UsersStore = UserStoreState & { actions: UserStoreActions };

export const usersStore = createStore<UsersStore>()((set) => ({
  users: [],
  actions: {
    setUsers: (nextUsers) =>
      set(() => ({
        users: nextUsers,
      })),
  },
}));

export const useUsers = () => useStore(usersStore, (state) => state.users);

export const usersActions = () => usersStore.getState().actions;
