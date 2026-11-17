import { useRef } from "react";
import { useCreateChatMessage } from "../hooks/useCreateChatMessage";
import styles from "./Chat.module.scss";
import { useChat } from "../stores/chatStore";
import { useUsers } from "../stores/userStore";
import { useUserId } from "../../auth/stores/authStore";

type ChatProps = {
  roomId: string;
  shown: boolean;
};

function Chat({ roomId, shown }: ChatProps) {
  const inputRef = useRef<HTMLInputElement>(null);
  const messagesRef = useRef<HTMLDivElement>(null);

  const { createChatMessageHandler } = useCreateChatMessage();
  const chatMessages = useChat();
  const users = useUsers();
  const userId = useUserId();

  const onSubmit: React.SubmitEventHandler<HTMLFormElement> = (ev) => {
    ev.preventDefault();

    const formData = new FormData(ev.target);
    const message = formData.get("message")?.toString();

    createChatMessageHandler(roomId, message).then(() => {
      messagesRef.current?.scrollTo({ behavior: "smooth", top: messagesRef.current.scrollHeight });
    });

    if (inputRef.current) {
      inputRef.current.value = "";
    }
  };

  return (
    shown && (
      <div className={styles.chat}>
        <div ref={messagesRef} className={styles.chat__messages}>
          {chatMessages.map((msg) => {
            const date = new Date(msg.sent_at);
            const hours = date.getHours().toString();
            const minutes = date.getMinutes().toString();

            const wrapperClassName =
              styles["chat-message-wrapper"] +
              " " +
              (userId === msg.user_id
                ? styles["chat-message-wrapper--mine"]
                : styles["chat-message-wrapper--others"]);

            const messageClassName =
              styles["chat-message"] +
              " " +
              (userId === msg.user_id
                ? styles["chat-message--mine"]
                : styles["chat-message--others"]);

            return (
              <div className={wrapperClassName}>
                <div className={messageClassName}>
                  {msg.user_id !== userId && (
                    <div className={styles["chat-message__user-name"]}>
                      {users.find((user) => user.id === msg.user_id)?.name}
                    </div>
                  )}
                  <p className={styles["chat-message__msg"]}>{msg.content}</p>
                  <time className={styles["chat-message__date"]}>
                    {hours.padStart(2, "0")}:{minutes.padStart(2, "0")}
                  </time>
                </div>
              </div>
            );
          })}
        </div>
        <form onSubmit={onSubmit}>
          <input
            ref={inputRef}
            type="text"
            name="message"
            placeholder="Enter your message"
            className={styles.chat__input}
          />
        </form>
      </div>
    )
  );
}

export default Chat;
