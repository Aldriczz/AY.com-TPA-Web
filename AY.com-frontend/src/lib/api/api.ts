const API_BASE_URL = "http://localhost:8080/api/v1";

interface FetchOptions<T = unknown> {
  method?: string;
  body?: T;
  requiresAuth?: boolean;
}
export async function fetchAPI<T, U = unknown>(
  endpoint: string,
  options: FetchOptions<U> = {}
): Promise<T> {
  const {
    method = "GET",
    body = null,
    requiresAuth = false
  } = options;

  const headers: Record<string, string> = {};

  if (!(body instanceof FormData)) {
    headers["Content-Type"] = "application/json";
  }

  if (requiresAuth) {
    const token = localStorage.getItem("token");
    if (token) {
      headers["Authorization"] = `Bearer ${token}`;
    }
  }

  const processedBody = body instanceof FormData ? body : (body ? JSON.stringify(body) : null);

  const requestOptions: RequestInit = {
    method,
    headers,
    body: processedBody,
  };

  console.log("Sending request to:", `${API_BASE_URL}${endpoint}`);
  console.log("Method:", method);
  console.log("Headers:", headers);
  console.log("Body type:", body instanceof FormData ? "FormData" : typeof body);

  const response = await fetch(`${API_BASE_URL}${endpoint}`, requestOptions);

  if (!response.ok) {
    const error = await response.json();
    throw new Error(error.message || "Request failed");
  }

  return response.json() as Promise<T>;
}