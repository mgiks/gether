export type RoomRouteState = {
  userRole: "owner" | "viewer";
};

export const roomPath = (id: string) => `/rooms/${id}`;
