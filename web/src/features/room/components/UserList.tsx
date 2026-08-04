import { useUserId } from "../../auth/stores/authStore";
import { useUsers } from "../stores/usersStore";
import type { User } from "../types/user";

function UserList() {
  const users = useUsers();
  const userId = useUserId();

  return (
    <div>
      {sortUsers(userId, users).map((user) => {
        return user.connected && <div key={user.id}>{user.name}</div>;
      })}
    </div>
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
