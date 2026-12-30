export interface User {
  id: number;
  username: string;
  email: string;
  created_at: string;
  updated_at: string;
}

export interface AuthTokens {
  access_token: string;
  refresh_token: string;
}

export interface LoginPayload {
  email: string;
  password: string;
}

export interface RegisterPayload {
  username: string;
  email: string;
  password: string;
}

export interface Role {
  Id: number;
  Name: string;
  Description: string;
  CreatedAt: string;
  UpdatedAt: string;
}

export interface RolePermission {
  Id: number;
  RoleId: number;
  PermissionId: number;
  CreatedAt: string;
  UpdatedAt: string;
}

export interface RolePayload {
  name: string;
  description: string;
}

export interface ApiMessageResponse<T> {
  message: string;
  data: T;
}
