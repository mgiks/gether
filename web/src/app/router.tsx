import { createBrowserRouter, RouterProvider } from "react-router";
import MainPage from "./pages/MainPage";
import RoomPage from "./pages/RoomPage";
import SignUpPage from "./pages/SignUpPage";
import LogInPage from "./pages/LogInPage";

const router = createBrowserRouter([
  {
    path: "/",
    Component: MainPage,
  },
  {
    path: "/rooms/:roomId",
    Component: RoomPage,
  },
  {
    path: "/signup",
    Component: SignUpPage,
  },
  {
    path: "/login",
    Component: LogInPage,
  },
]);

function AppRouter() {
  return <RouterProvider router={router} />;
}

export default AppRouter;
