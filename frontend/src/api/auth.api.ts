import { apiClient, refreshAuthTokens, tokenStorage } from './client';
import type {
  ApiMessageResponse,
  AuthTokens,
  LoginPayload,
  RegisterPayload,
  Role,
  RolePayload,
  RolePermission,
  User,
} from '../types/auth';

export const authApi = {
  async register(payload: RegisterPayload): Promise<User> {
    const { data } = await apiClient.post<ApiMessageResponse<User>>('/api/v1/auth/create', payload);
    return data.data;
  },

  async login(payload: LoginPayload): Promise<AuthTokens> {
    const { data } = await apiClient.post<ApiMessageResponse<AuthTokens>>('/api/v1/auth/login', payload);
    tokenStorage.setTokens(data.data);
    return data.data;
  },

  async logout(): Promise<void> {
    const refreshToken = tokenStorage.getRefreshToken();
    try {
      if (refreshToken) {
        await apiClient.post('/api/v1/auth/logout', { refresh_token: refreshToken });
      }
    } finally {
      tokenStorage.clear();
    }
  },

  async refresh(): Promise<AuthTokens | null> {
    return refreshAuthTokens();
  },

  async getProfile(): Promise<User> {
    const { data } = await apiClient.get<ApiMessageResponse<User>>('/api/v1/auth/profile');
    return data.data;
  },

  async getMyRoles(): Promise<Role[]> {
    const { data } = await apiClient.get<ApiMessageResponse<Role[] | null>>('/api/v1/auth/me/roles');
    return data.data ?? [];
  },

  async getAllRoles(): Promise<Role[]> {
    const { data } = await apiClient.get<ApiMessageResponse<Role[] | null>>('/api/v1/auth/roles');
    return data.data ?? [];
  },

  async createRole(payload: RolePayload): Promise<Role> {
    const { data } = await apiClient.post<ApiMessageResponse<Role>>('/api/v1/auth/roles', payload);
    return data.data;
  },

  async updateRole(id: number, payload: RolePayload): Promise<Role> {
    const { data } = await apiClient.put<ApiMessageResponse<Role>>(`/api/v1/auth/roles/${id}`, payload);
    return data.data;
  },

  async deleteRole(id: number): Promise<void> {
    await apiClient.delete(`/api/v1/auth/roles/${id}`);
  },

  async assignRoleToUser(userId: number, roleId: number): Promise<void> {
    await apiClient.post(`/api/v1/auth/roles/${userId}/assign/${roleId}`);
  },

  async getAllRolePermissions(): Promise<RolePermission[]> {
    const { data } = await apiClient.get<ApiMessageResponse<RolePermission[] | null>>('/api/v1/auth/role-permissions');
    return data.data ?? [];
  },

  async assignPermissionToRole(roleId: number, permissionId: number): Promise<RolePermission> {
    const { data } = await apiClient.post<ApiMessageResponse<RolePermission>>(
      `/api/v1/auth/roles/${roleId}/permissions`,
      { permission_id: permissionId }
    );
    return data.data;
  },

  async removePermissionFromRole(roleId: number, permissionId: number): Promise<void> {
    await apiClient.delete(`/api/v1/auth/roles/${roleId}/permissions`, {
      data: { permission_id: permissionId },
    });
  },
};
