import type React from "react";
import { createContext, useState } from "react";

export const AuthContext = createContext<{ authToken: string, setAuthToken: React.Dispatch<string> }>({ authToken: "", setAuthToken: () => { } })

function AuthProvider({ children }: React.PropsWithChildren) {
  const [authToken, setAuthToken] = useState("")

  return (
    <AuthContext.Provider value={{ authToken, setAuthToken }}>
      {children}
    </AuthContext.Provider>
  )
}

export default AuthProvider
