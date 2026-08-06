import { create } from "zustand";

type AuthStoreState = {
  isLoggedIn: boolean;
  userName: string;
  userId: string;
};

type AuthStoreActions = {
  setIsLoggedIn: (nextIsLoggedIn: boolean) => void;
  setUserName: (nextUserName: string) => void;
  setUserId: (nextUserId: string) => void;
};

type AuthStore = AuthStoreState & { actions: AuthStoreActions };

export const authStore = create<AuthStore>()((set) => ({
  isLoggedIn: false,
  userName: "",
  userId: "",
  actions: {
    setIsLoggedIn: (nextIsLoggedIn) =>
      set(() => ({
        isLoggedIn: nextIsLoggedIn,
      })),
    setUserName: (nextUserName) =>
      set(() => ({
        userName: nextUserName,
      })),
    setUserId: (nextUserId) => set(() => ({ userId: nextUserId })),
  },
}));

export const useIsLoggedIn = () => authStore((state) => state.isLoggedIn);
export const useUserName = () => authStore((state) => state.userName);
export const useUserId = () => authStore((state) => state.userId);

export const authActions = () => authStore((state) => state.actions);
