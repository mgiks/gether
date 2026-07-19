import { useUsers } from "../stores/usersStore";

function UserList() {
  const users = useUsers();

  return (
    <div>
      {users.map((user) => {
        return <div key={user.name}>{user.name}</div>;
      })}
    </div>
  );
}

// function sortNames(userName: string, ownerName: string, userNames: string[]) {
//   return userNames.toSorted((a, b) => {
//     const rank = (name: string) => {
//       if (name === userName) return 0
//       if (name === ownerName) return 1
//       return 2
//     }
//
//     return rank(a) - rank(b)
//   })
// }

export default UserList;
