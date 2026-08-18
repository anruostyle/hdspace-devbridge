// Entry point for the devbridge dashboard web console.
// Provides a UI for managing tunnel connections.

interface Tunnel {
  id: string;
  localPort: number;
  remotePort: number;
  protocol: 'tcp' | 'udp';
  status: 'active' | 'inactive' | 'error';
}

interface ApiResponse<T> {
  code: number;
  message: string;
  data: T;
}

const API_BASE: string = import.meta.env.VITE_API_BASE ?? 'http://localhost:13000';

async function fetchTunnels(): Promise<Tunnel[]> {
  const response = await fetch(`${API_BASE}/api/v1/tunnels`);
  const body: ApiResponse<Tunnel[]> = await response.json();
  if (body.code !== 0) {
    throw new Error(body.message);
  }
  return body.data;
}

export { fetchTunnels };
export type { Tunnel, ApiResponse };
