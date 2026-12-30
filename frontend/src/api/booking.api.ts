import { apiClient } from './client';
import type { Booking, CreateBookingPayload, CreateBookingResponse } from '../types/booking';

export const bookingApi = {
  async createBooking(payload: CreateBookingPayload): Promise<CreateBookingResponse> {
    const { data } = await apiClient.post<CreateBookingResponse>('/api/v1/booking', payload);
    return data;
  },

  async confirmBooking(idempotencyKey: string): Promise<Booking> {
    const { data } = await apiClient.post<{ booking: Booking }>(`/api/v1/booking/confirm/${idempotencyKey}`);
    return data.booking;
  },

  async getUserBookings(userId: number): Promise<Booking[]> {
    const { data } = await apiClient.get<{ success: boolean; data: Booking[] }>(`/api/v1/booking/user/${userId}`);
    return data.data ?? [];
  },
};
