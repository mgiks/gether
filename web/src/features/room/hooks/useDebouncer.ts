import { useRef } from "react";

export function useDebounce(waitInMs: number) {
  const timeoutId = useRef(-1);

  return (func: () => void) => {
    if (timeoutId.current === -1) {
      func();
      timeoutId.current = 0;
    }

    clearTimeout(timeoutId.current);

    timeoutId.current = setTimeout(() => {
      func();
      timeoutId.current = -1;
    }, waitInMs);
  };
}
