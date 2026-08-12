import { createStore } from "zustand/vanilla";
import { useStore } from "zustand";
import type { ChatMessage } from "../types/chatMessage";

type ChatStoreState = {
  messages: ChatMessage[];
};

type ChatStoreActions = {
  setMessages: (
    nextMessages:
      | ChatStoreState["messages"]
      | ((currentMessages: ChatStoreState["messages"]) => ChatStoreState["messages"]),
  ) => void;
  clearChatState: () => void;
};

type ChatStore = ChatStoreState & { actions: ChatStoreActions };

const chatStoreInitialState: ChatStoreState = {
  messages: [],
};

export const chatStore = createStore<ChatStore>()((set) => ({
  ...chatStoreInitialState,
  actions: {
    setMessages: (nextMessages) => {
      set((state) => ({
        messages: typeof nextMessages === "function" ? nextMessages(state.messages) : nextMessages,
      }));
    },
    clearChatState: () => {
      set(() => chatStoreInitialState);
    },
  },
}));

export const useChat = () => useStore(chatStore, (state) => state.messages);

export const chatActions = () => chatStore.getState().actions;
