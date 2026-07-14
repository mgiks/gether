export type User = {
  name: string
  role: UserRole
}

export type UserRole = "owner" | "viewer"

