import type { ApiErrorResponse, ApiResponse } from "../types/api";

export async function apiCall<TResponse>(
  input: RequestInfo | URL,
  init?: RequestInit,
): Promise<ApiResponse<TResponse>> {
  let fetchParams: RequestInit = {
    ...init,
    headers: {
      "Content-Type": "application/json",
      ...init?.headers,
    },
  };

  const resp = await fetch(input, fetchParams);
  const jsonResp = await resp.json();

  if (!resp.ok) {
    const errResp = jsonResp as ApiErrorResponse;
    throw new Error(`Failed to make an api call: ${errResp.error}`);
  }

  return jsonResp as ApiResponse<TResponse>;
}
