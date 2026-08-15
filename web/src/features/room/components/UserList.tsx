import { useUserId } from "../../auth/stores/authStore";
import { useUsers } from "../stores/userStore";
import type { User } from "../types/user";

function UserList() {
  const users = useUsers();
  const userId = useUserId();

  return (
    <ul>
      {sortUsers(userId, users).map((user) => {
        return user.connected && <li key={user.id}>{user.name}</li>;
      })}
    </ul>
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

export default UserList;
