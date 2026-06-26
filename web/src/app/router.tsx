import { createBrowserRouter, RouterProvider } from "react-router"
import MainPage from "./pages/MainPage"
import RoomPage from "./pages/RoomPage"

const router = createBrowserRouter([
  {
    path: "/",
    Component: MainPage,
  },
  {
    path: "/rooms/:roomId",
    Component: RoomPage,
  }
])

function AppRouter() {
  return <RouterProvider router={router} />
}

export default AppRouter
