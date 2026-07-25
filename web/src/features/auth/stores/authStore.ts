import { create } from "zustand";

type AuthStoreState = {
  isLoggedIn: boolean;
  userId: string;
};

type AuthStoreActions = {
  setIsLoggedIn: (nextIsLoggedIn: boolean) => void;
  setUserId: (nextUserId: string) => void;
};

type AuthStore = AuthStoreState & { actions: AuthStoreActions };

export const authStore = create<AuthStore>()((set) => ({
  isLoggedIn: false,
  userId: "",
  actions: {
    setIsLoggedIn: (nextIsLoggedIn) =>
      set(() => ({
        isLoggedIn: nextIsLoggedIn,
      })),
    setUserId: (nextUserId) => set(() => ({ userId: nextUserId })),
  },
}));

export const useIsLoggedIn = () => authStore((state) => state.isLoggedIn);
export const useUserId = () => authStore((state) => state.userId);

export const authActions = () => authStore((state) => state.actions);
