
import { Request, Response } from "express";
import { createBookingService, finalizedBookingService, getUserBookingsService } from "../services/booking.services";
import { StatusCodes } from "http-status-codes";
import { BadRequestError, ForbiddenError } from "../utils/errors/app.error";


export const createBookingHandler = async (req:Request,res:Response) =>{
    

    const booking = await createBookingService(req.body);
  


    res.status(StatusCodes.OK).json({
        bookingId: booking.bookingId,
        idempotencyKey: booking.idempotencyKey
    })
}

export const confirmBookingHandler = async (req:Request,res:Response) => {

   
 
    const booking = await finalizedBookingService(req.params.idempotencyKey);

    res.status(StatusCodes.OK).json({
        booking
    })
}

export const getUserBookingsHandler = async (req: Request, res: Response) => {
    const userId = Number(req.params.userId);
    if (!Number.isInteger(userId) || userId <= 0) {
        throw new BadRequestError("Invalid userId");
    }

    const headerUserId = req.header("X-User-Id");
    if (headerUserId && Number(headerUserId) !== userId) {
        throw new ForbiddenError("You can only view your own bookings");
    }

    const bookings = await getUserBookingsService(userId);
    res.status(StatusCodes.OK).json({
        success: true,
        data: bookings
    });
}