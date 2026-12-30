export type BookingStatus = 'PENDING' | 'CONFIRM' | 'CANCELLED';

export interface IdempotencyRecord {
  id: number;
  idemKey: string;
  finalized: boolean;
  bookingId: number;
  createdAt: string;
  updatedAt: string;
}

export interface Booking {
  id: number;
  userId: number;
  hotelId: number;
  roomCategoryId: number;
  bookingAmount: number;
  checkInDate: string;
  checkOutDate: string;
  status: BookingStatus;
  totalGuest: number;
  createdAt: string;
  updatedAt: string;
  ideompotency?: IdempotencyRecord | null;
}

export interface CreateBookingPayload {
  userId: number;
  hotelId: number;
  roomCategoryId: number;
  bookingAmount: number;
  totalGuest?: number;
  checkInDate: string;
  checkOutDate: string;
}

export interface CreateBookingResponse {
  bookingId: number;
  idempotencyKey: string;
}
