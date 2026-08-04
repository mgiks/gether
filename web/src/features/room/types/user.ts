export type User = {
  id: string;
  name: string;
  role: UserRole;
  connected: boolean;
};

export type UserRole = "owner" | "viewer";
