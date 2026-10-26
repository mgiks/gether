import { useRef } from "react";
import { useCreateChatMessage } from "../hooks/useCreateChatMessage";
import styles from "./Chat.module.scss";
import { useChat } from "../stores/chatStore";
import { useUsers } from "../stores/userStore";

type ChatProps = {
  roomId: string;
  shown: boolean;
};

function Chat({ roomId, shown }: ChatProps) {
  const inputRef = useRef<HTMLInputElement>(null);

  const { createChatMessageHandler } = useCreateChatMessage();
  const chatMessages = useChat();
  const users = useUsers();

  const onSubmit: React.SubmitEventHandler<HTMLFormElement> = (ev) => {
    ev.preventDefault();

    const formData = new FormData(ev.target);
    const message = formData.get("message")?.toString();

    createChatMessageHandler(roomId, message);

    if (inputRef.current) {
      inputRef.current.value = "";
    }
  };

  return (
    shown && (
      <div className={styles.chat}>
        <div className={styles.chat__messages}>
          {chatMessages.map((msg) => {
            const date = new Date(msg.sent_at);

            return (
              <div className={styles["chat-message"]}>
                <div className={styles["chat-message__user-name"]}>
                  {users.find((user) => user.id === msg.user_id)?.name}
                </div>
                <div>{msg.content}</div>
                <time className={styles["chat-message__date"]}>
                  {date.getHours()}:{date.getMinutes()}
                </time>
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
