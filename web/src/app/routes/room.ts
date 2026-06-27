import type { UserRole } from "../../features/room/types/types";

export type RoomRouteState = {
  userId: string
  userRole: UserRole;
};

export const roomPath = (id: string) => `/rooms/${id}`;
