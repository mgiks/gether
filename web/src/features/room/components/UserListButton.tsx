import { useRef } from "react";
import { useUserId } from "../../auth/stores/authStore";
import { useUsers } from "../stores/userStore";
import styles from "./UserListButton.module.scss";
import { UserRole, type User } from "../types/user";

function UserListButton() {
  const modalRef = useRef<HTMLDialogElement>(null);
  const users = useUsers();

  return (
    <div className={styles["button-wrapper"]}>
      <button
        className={styles.button}
        onClick={() => {
          modalRef.current?.showModal();
        }}
      >
        <i className="fas fa-user"></i>
      </button>
      <p>{users.filter((u) => u.connected).length}</p>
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
    <dialog ref={ref} closedby="any" className={styles.modal}>
      <h1 className={styles.list__title}>Users</h1>
      <ul className={styles.list}>
        {sortUsers(userId, users).map((user) => {
          return (
            user.connected && (
              <li key={user.id} className={styles.list__item}>
                <i
                  className={
                    user.role === UserRole.Owner
                      ? styles["crown-icon"] + " " + "fas fa-web-awesome"
                      : styles["user-icon"] + " " + "fa-solid fa-user"
                  }
                />
                <p>{user.name}</p>
              </li>
            )
          );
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
