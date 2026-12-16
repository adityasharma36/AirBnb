
import { bookingDto } from '../dto/booking.dto';
import { confirmBooking, createBooking, createIdempotencyKey, finalizedIdempotencyKey, getIdempotencyKeyWithLock } from '../repositories/booking.repositories'
import { BadRequestError,  InternalServerError,  NotFoundError } from '../utils/errors/app.error';
import { generateIdempotencyKey } from '../utils/generateIdempotencyKey'
import PrismaClient from '../prisma/client'
import { redlock } from '../config/redis.config';
import { serverConfig } from '../config';
import { getAvailbleRoom, updateBookingIdToRoom } from '../api/hotel.api';


type availableRoom = {
    id: number,
    roomCategoryId: number,
    dateOfAvailbiltiy: Date
}
export async function createBookingService(bookingDto:bookingDto){

    let locks;
    const ttl = serverConfig.LOCK_TTL;

    // based on available Room not hotelId

    const hotelResource = `hotel:${bookingDto.hotelId}`
    const availableRoom = await getAvailbleRoom(bookingDto.roomCategoryId,bookingDto.checkInDate,bookingDto.checkOutDate);

    const checkInDate = new Date(bookingDto.checkInDate);

    const checkOutDate = new Date(bookingDto.checkOutDate)
    
    const totalNight = Math.ceil((checkOutDate.getTime()- checkInDate.getTime() )/(1000*60*60*24));

    if(availableRoom.length === 0 || availableRoom.length < totalNight){

        throw new BadRequestError("No room available for given Days")

    }

    try {
        locks = await redlock.acquire([hotelResource],ttl);
        console.log('locks acquire', locks);

        const booking = await createBooking({
            userId:bookingDto.userId,
            hotelId: bookingDto.hotelId,
            bookingAmount:bookingDto.bookingAmount,
            roomCategoryId: bookingDto.roomCategoryId,
            checkInDate: new Date(bookingDto.checkInDate),
            checkOutDate: new Date(bookingDto.checkOutDate),
            totalGuest: bookingDto.totalGuest

        })
        console.log("booking is ", booking)
        const idempotencyKey = generateIdempotencyKey();

        await createIdempotencyKey(idempotencyKey,booking.id);

        await updateBookingIdToRoom(booking.id,availableRoom.data.map((room:availableRoom) =>room.id));
        
        return {
            bookingId:booking.id,
            idempotencyKey:idempotencyKey
            }   
         } 
    catch (error) {
        throw new InternalServerError('hotel already booked')
    }
    
  

}

export async function finalizedBookingService(idempotencyKey:string){

    return await PrismaClient.$transaction(async (tx)=>{

         const idempotencyKeyData = await getIdempotencyKeyWithLock(tx,idempotencyKey);

        if(!idempotencyKeyData){
            throw new NotFoundError("idempotencyKey not found")
        }

        if(idempotencyKeyData.finalized){
            throw new BadRequestError("idempotencyKey already finalized ")
        }
        const booking = await confirmBooking(tx,idempotencyKeyData.bookingId)
        await finalizedIdempotencyKey(tx,idempotencyKey);
        // mark if booking failed 
    return booking;

    })
    
}