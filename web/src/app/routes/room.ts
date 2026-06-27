export type RoomRouteState = {
  userId: string
  userRole: "owner" | "viewer";
};

export const roomPath = (id: string) => `/rooms/${id}`;
