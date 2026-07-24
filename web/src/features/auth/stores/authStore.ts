import { create } from "zustand";

type AuthStoreState = {
  isLoggedIn: boolean;
};

type AuthStoreActions = {
  setIsLoggedIn: (nextIsLoggedIn: boolean) => void;
};

type AuthStore = AuthStoreState & { actions: AuthStoreActions };

export const authStore = create<AuthStore>()((set) => ({
  isLoggedIn: false,
  actions: {
    setIsLoggedIn: (nextIsLoggedIn) =>
      set(() => ({
        isLoggedIn: nextIsLoggedIn,
      })),
  },
}));

export const useIsLoggedIn = () => authStore((state) => state.isLoggedIn);

export const authActions = () => authStore((state) => state.actions);
