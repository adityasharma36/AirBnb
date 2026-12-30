export interface Hotel {
  id: number;
  name: string;
  address: string;
  location: string;
  rating: number | null;
  ratingCount: number | null;
  createdAt?: string;
  updatedAt?: string;
  deletedAt?: string | null;
}

export interface CreateHotelPayload {
  name: string;
  address: string;
  location: string;
  rating?: number;
  ratingCount?: number;
}

export type RoomType = 'SINGLE' | 'DOUBLE' | 'FAMILY' | 'DELUXE' | 'SUITE';

export interface RoomCategory {
  id: number;
  hotelId: number;
  price: number;
  roomType: RoomType;
  roomCount: number;
  createdAt?: string;
  updatedAt?: string;
  deletedAt?: string | null;
}

export interface Room {
  id: number;
  hotelId: number;
  roomCategoryId: number;
  dateOfAvailability: string;
  price: number;
  bookingId: number | null;
  createdAt?: string;
  updatedAt?: string;
  deletedAt?: string | null;
}

export interface GenerateRoomsPayload {
  roomCategoryId: number;
  startDate: string;
  endDate: string;
  scheduleType: 'immediately' | 'scheduled';
  scheduledAt?: string;
  priceOverride?: number;
}

export interface SchedulerStatus {
  isRunning?: boolean;
  cronExpression?: string;
  [key: string]: unknown;
}

export interface HotelApiResponse<T> {
  message: string;
  data: T;
  success: boolean;
}
