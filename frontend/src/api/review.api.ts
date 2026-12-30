import { apiClient } from './client';
import type { CreateReviewPayload, Review, ReviewApiResponse, UpdateReviewPayload } from '../types/review';

export const reviewApi = {
  async getAllReviews(): Promise<Review[]> {
    const { data } = await apiClient.get<ReviewApiResponse<Review[] | null>>('/api/v1/reviews');
    return data.data ?? [];
  },

  async getReviewsByHotel(hotelId: number): Promise<Review[]> {
    const { data } = await apiClient.get<ReviewApiResponse<Review[] | null>>('/api/v1/reviews/hotel', {
      params: { hotel_id: hotelId },
    });
    return data.data ?? [];
  },

  async getReviewsByUser(userId: number): Promise<Review[]> {
    const { data } = await apiClient.get<ReviewApiResponse<Review[] | null>>('/api/v1/reviews/user', {
      params: { user_id: userId },
    });
    return data.data ?? [];
  },

  async createReview(payload: CreateReviewPayload): Promise<Review> {
    const { data } = await apiClient.post<ReviewApiResponse<Review>>('/api/v1/reviews', payload);
    return data.data;
  },

  async updateReview(id: number, payload: UpdateReviewPayload): Promise<Review> {
    const { data } = await apiClient.put<ReviewApiResponse<Review>>(`/api/v1/reviews/${id}`, payload);
    return data.data;
  },

  async deleteReview(id: number): Promise<void> {
    await apiClient.delete(`/api/v1/reviews/${id}`);
  },
};
