import { apiClient } from './client';
import type {
  CreateHotelPayload,
  GenerateRoomsPayload,
  Hotel,
  HotelApiResponse,
  Room,
  RoomCategory,
  SchedulerStatus,
} from '../types/hotel';

export const hotelApi = {
  async getAllHotels(): Promise<Hotel[]> {
    const { data } = await apiClient.get<HotelApiResponse<Hotel[]>>('/api/v1/hotels');
    return data.data ?? [];
  },

  async getHotelById(id: number): Promise<Hotel> {
    const { data } = await apiClient.get<HotelApiResponse<Hotel>>(`/api/v1/hotels/${id}`);
    return data.data;
  },

  async createHotel(payload: CreateHotelPayload): Promise<Hotel> {
    const { data } = await apiClient.post<HotelApiResponse<Hotel>>('/api/v1/hotels', payload);
    return data.data;
  },

  async deleteHotel(id: number): Promise<void> {
    await apiClient.delete(`/api/v1/hotels/${id}`);
  },

  async getRoomCategories(hotelId?: number): Promise<RoomCategory[]> {
    const { data } = await apiClient.get<HotelApiResponse<RoomCategory[]>>('/api/v1/room-categories', {
      params: hotelId ? { hotelId } : undefined,
    });
    return data.data ?? [];
  },

  async getAvailableRooms(
    roomCategoryId: number,
    checkInDate: string,
    checkOutDate: string
  ): Promise<Room[]> {
    const { data } = await apiClient.get<{ message: Room[]; success: boolean }>('/api/v1/rooms/available', {
      params: { roomCategoryId, checkInDate, checkOutDate },
    });
    return Array.isArray(data.message) ? data.message : [];
  },

  async generateRooms(payload: GenerateRoomsPayload): Promise<void> {
    await apiClient.post('/api/v1/rooms/generation', payload);
  },

  async getSchedulerStatus(): Promise<SchedulerStatus> {
    const { data } = await apiClient.get<{ data?: SchedulerStatus; message?: unknown }>('/api/v1/scheduler/status');
    return (data.data ?? data) as SchedulerStatus;
  },

  async startScheduler(): Promise<string> {
    const { data } = await apiClient.post<{ message?: string }>('/api/v1/scheduler/start');
    return data.message ?? 'Scheduler started';
  },

  async stopScheduler(): Promise<string> {
    const { data } = await apiClient.post<{ message?: string }>('/api/v1/scheduler/stop');
    return data.message ?? 'Scheduler stopped';
  },

  async extendAvailability(): Promise<string> {
    const { data } = await apiClient.post<{ message?: string }>('/api/v1/scheduler/extend');
    return data.message ?? 'Availability extension triggered';
  },
};
