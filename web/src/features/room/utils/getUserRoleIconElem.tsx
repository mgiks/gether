import { UserRole } from "../types/user";
import styles from "./getUserRoleIconElem.module.scss";

export function getUserRoleIconElem(role?: UserRole) {
  if (!role) return;

  return (
    <i
      className={
        role === UserRole.Owner
          ? styles["crown-icon"] + " " + "fas fa-web-awesome"
          : styles["user-icon"] + " " + "fa-solid fa-user"
      }
    />
  );
}
