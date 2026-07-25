export type User = {
  id: string;
  name: string;
  role: UserRole;
};

export type UserRole = "owner" | "viewer";
