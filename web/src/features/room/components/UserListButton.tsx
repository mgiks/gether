import { useRef } from "react";
import { useUserId } from "../../auth/stores/authStore";
import { useUsers } from "../stores/userStore";
import styles from "./UserListButton.module.scss";
import type { User } from "../types/user";

function UserListButton() {
  const modalRef = useRef<HTMLDialogElement>(null);
  const users = useUsers();

  return (
    <div className={styles.component}>
      <button
        className={styles.button}
        onClick={() => {
          modalRef.current?.showModal();
        }}
      >
        <i className="fas fa-user"></i>
      </button>
      <p>{users.length}</p>
      <UserList ref={modalRef} users={users} />
    </div>
  );
}

type UserListProps = {
  ref: React.RefObject<HTMLDialogElement | null>;
  users: User[];
};

function UserList({ ref, users }: UserListProps) {
  const userId = useUserId();

  return (
    <dialog ref={ref} closedby="any">
      <ul>
        {sortUsers(userId, users).map((user) => {
          return user.connected && <li key={user.id}>{user.name}</li>;
        })}
      </ul>
    </dialog>
  );
}

function sortUsers(userId: string, users: User[]) {
  return users.toSorted((a, b) => {
    const rank = (user: User) => {
      if (user.id === userId) return 0;
      if (user.role === "owner") return 1;
      return 2;
    };

    return rank(a) - rank(b);
  });
}

export default UserListButton;
