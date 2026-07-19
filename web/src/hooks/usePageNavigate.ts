import { useNavigate } from "react-router";

export function usePageNavigate() {
  const navigate = useNavigate();

  const navigateToMain = () => navigate("/");
  const navigateToSignUp = () => navigate("/signup");
  const navigateToLogIn = () => navigate("/login");
  const navigateToRoom = (roomId: string, userRole: string) =>
    navigate(`/rooms/${roomId}`, { state: userRole });

  return { navigateToMain, navigateToLogIn, navigateToSignUp, navigateToRoom };
}
