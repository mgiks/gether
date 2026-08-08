import { useNavigate } from "react-router";

export function usePageNavigate() {
  const navigate = useNavigate();

  const navigateToMain = () => navigate("/");
  const navigateToSignUp = () => navigate("/signup");
  const navigateToLogIn = () => navigate("/login");
  const navigateToRoom = (roomId: string) => navigate(`/rooms/${roomId}`);

  return { navigateToMain, navigateToLogIn, navigateToSignUp, navigateToRoom };
}
