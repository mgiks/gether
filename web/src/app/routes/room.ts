import type { UserRole } from "../../features/room/types/types";

export type RoomRouteState = {
  userRole: UserRole;
};

export const roomPath = (id: string) => `/rooms/${id}`;
