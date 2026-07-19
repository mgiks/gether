import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import "./index.css";
import AppRouter from "./app/router.tsx";
import AccessTokenProvider from "./features/auth/context/AccessTokenProvider.tsx";
import WsConnProvider from "./features/room/context/WsConnContext.tsx";

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <AccessTokenProvider>
      <WsConnProvider>
        <AppRouter />
      </WsConnProvider>
    </AccessTokenProvider>
  </StrictMode>,
);
