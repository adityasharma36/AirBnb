export interface Review {
  id: number;
  user_id: number;
  booking_id: number;
  hotel_id: number;
  comment: string;
  rating: number;
  created_at: string;
  updated_at: string;
  deleted_at?: string | null;
  is_synced: boolean;
}

export interface CreateReviewPayload {
  user_id: number;
  booking_id: number;
  hotel_id: number;
  comment: string;
  rating: number;
}

export interface UpdateReviewPayload {
  comment: string;
  rating: number;
}

export interface ReviewApiResponse<T> {
  success: boolean;
  message: string;
  data: T;
  error?: string;
}
