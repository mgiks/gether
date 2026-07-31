import { useRef } from "react";
import { useCreateChatMessage } from "../hooks/useCreateChatMessage";
import styles from "./Chat.module.scss";

type ChatProps = {
  roomId: string;
  shown: boolean;
};

function Chat({ roomId, shown }: ChatProps) {
  const inputRef = useRef<HTMLInputElement>(null);
  const { createChatMessageHandler } = useCreateChatMessage();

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
        <div className={styles.chat__messages}></div>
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
