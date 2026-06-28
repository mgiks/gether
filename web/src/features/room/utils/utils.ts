export function debouncer(waitInMs: number) {
  let timeoutId = -1;

  return (func: () => void) => {
    clearTimeout(timeoutId)
    timeoutId = setTimeout(() => {
      func()
    }, waitInMs)
  }
}
