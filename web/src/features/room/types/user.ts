export type User = {
  id: string;
  name: string;
  role: UserRole;
  connected: boolean;
};

export const UserRole = Object.freeze({
  Owner: "owner",
  Viewer: "viewer",
});

export type UserRole = (typeof UserRole)[keyof typeof UserRole];
