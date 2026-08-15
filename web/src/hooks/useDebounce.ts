import { useRef } from "react";

export function useDebounce(waitInMs: number, debounceFirstTime: boolean = false) {
  const timeoutId = useRef(-1);

  return (func: () => void) => {
    if (!debounceFirstTime && timeoutId.current === -1) {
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
