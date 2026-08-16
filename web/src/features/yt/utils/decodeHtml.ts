export function decodeHtml(input: string) {
  return new DOMParser().parseFromString(input, "text/html").documentElement.textContent;
}
