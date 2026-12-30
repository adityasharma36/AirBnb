import { bookingDto } from '../dto/booking.dto';
import { confirmBooking, createBooking, createIdempotencyKey, finalizedIdempotencyKey, getBookingsByUserId, getIdempotencyKeyWithLock } from '../repositories/booking.repositories'
import { BadRequestError, InternalServerError, NotFoundError } from '../utils/errors/app.error';
import { generateIdempotencyKey } from '../utils/generateIdempotencyKey'
import PrismaClient from '../prisma/client'
import { redlock } from '../config/redis.config';
import { serverConfig } from '../config';
import { getAvailbleRoom, updateBookingIdToRoom } from '../api/hotel.api';


type availableRoom = {
    id: number,
    roomCategoryId: number,
    dateOfAvailability: string | Date
}

function toDateKey(value: string | Date): string {
    return new Date(value).toISOString().slice(0, 10);
}

export async function createBookingService(bookingDto: bookingDto) {
    const ttl = serverConfig.LOCK_TTL;

    const checkInDate = new Date(bookingDto.checkInDate);
    const checkOutDate = new Date(bookingDto.checkOutDate);

    if (Number.isNaN(checkInDate.getTime()) || Number.isNaN(checkOutDate.getTime())) {
        throw new BadRequestError("Invalid checkInDate or checkOutDate");
    }

    const totalNight = Math.ceil((checkOutDate.getTime() - checkInDate.getTime()) / (1000 * 60 * 60 * 24));
    if (totalNight <= 0) {
        throw new BadRequestError("checkOutDate must be after checkInDate");
    }

    const hotelResource = `hotel:${bookingDto.hotelId}`;
    const availableRoomResponse = await getAvailbleRoom(
        bookingDto.roomCategoryId,
        bookingDto.checkInDate,
        bookingDto.checkOutDate
    );

    const rooms: availableRoom[] = Array.isArray(availableRoomResponse)
        ? availableRoomResponse
        : (availableRoomResponse?.message ?? availableRoomResponse?.data ?? []);

    // Select one available room per night in [checkInDate, checkOutDate)
    const checkInKey = toDateKey(checkInDate);
    const checkOutKey = toDateKey(checkOutDate);
    const roomByNight = new Map<string, availableRoom>();
    for (const room of rooms) {
        const dateKey = toDateKey(room.dateOfAvailability);
        if (dateKey >= checkInKey && dateKey < checkOutKey && !roomByNight.has(dateKey)) {
            roomByNight.set(dateKey, room);
        }
    }

    const selectedRooms = Array.from(roomByNight.values());
    if (selectedRooms.length < totalNight) {
        throw new BadRequestError("No room available for given Days");
    }

    let lock;
    try {
        lock = await redlock.acquire([hotelResource], ttl);
        console.log('locks acquire', lock);
    } catch (error) {
        console.error('Failed to acquire lock:', error);
        throw new InternalServerError('hotel already booked');
    }

    try {
        const booking = await createBooking({
            userId: bookingDto.userId,
            hotelId: bookingDto.hotelId,
            bookingAmount: bookingDto.bookingAmount,
            roomCategoryId: bookingDto.roomCategoryId,
            checkInDate,
            checkOutDate,
            ...(bookingDto.totalGuest !== undefined ? { totalGuest: bookingDto.totalGuest } : {})
        });
        console.log("booking is ", booking);

        const idempotencyKey = generateIdempotencyKey();
        await createIdempotencyKey(idempotencyKey, booking.id);

        await updateBookingIdToRoom(
            booking.id,
            selectedRooms.map((room) => room.id)
        );

        return {
            bookingId: booking.id,
            idempotencyKey
        };
    } catch (error) {
        console.error('Failed to create booking:', error);
        throw error;
    } finally {
        await lock.release().catch((err) => console.error('Failed to release lock:', err));
    }
}

export async function finalizedBookingService(idempotencyKey: string) {
    return await PrismaClient.$transaction(async (tx) => {
        const idempotencyKeyData = await getIdempotencyKeyWithLock(tx, idempotencyKey);

        if (!idempotencyKeyData) {
            throw new NotFoundError("idempotencyKey not found");
        }

        if (idempotencyKeyData.finalized) {
            throw new BadRequestError("idempotencyKey already finalized ");
        }
        const booking = await confirmBooking(tx, idempotencyKeyData.bookingId);
        await finalizedIdempotencyKey(tx, idempotencyKey);
        return booking;
    });
}

export async function getUserBookingsService(userId: number) {
    if (!Number.isInteger(userId) || userId <= 0) {
        throw new BadRequestError("Invalid userId");
    }
    return await getBookingsByUserId(userId);
}
