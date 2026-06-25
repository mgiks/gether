import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import "./index.css"
import MainPage from './pages/MainPage.tsx'
import { createBrowserRouter, RouterProvider } from 'react-router'
import RoomPage from './pages/RoomPage.tsx'

const router = createBrowserRouter([
  {
    path: "/",
    Component: MainPage,
  },
  {
    path: "/room/:roomId",
    Component: RoomPage,
  }
])

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <RouterProvider router={router} />
  </StrictMode>,
)
