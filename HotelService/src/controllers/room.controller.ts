import { Request, Response } from "express";

import { StatusCodes } from "http-status-codes";
import { addJobToQueue } from "../producer/job.producer";
import { getAvailbleRoomService, getRoomCategoriesService, getRoomCategoryByIdService, updateBookingIdToRoomService } from "../services/room.service";



export async function  createBulkRoomHandler(req:Request,res:Response){
    
   await addJobToQueue(req.body);

    res.status(StatusCodes.ACCEPTED).json({
        message:"Room Generation Job is Added",
        data : {},
        success : true
    })
}

export async function getAvailableRoomHandler(req:Request,res:Response){
    const {roomCategoryId,checkInDate,checkOutDate} = req.query
    const response = await getAvailbleRoomService(Number(roomCategoryId),checkInDate as string,checkOutDate as string);

    res.status(StatusCodes.OK).json({
        message:response,
        success:true
    })
}

export async function updateRoomHandler(req:Request,res:Response){
    const response = await updateBookingIdToRoomService(req.body);

    res.status(StatusCodes.OK).json({
        message:response,
        success: true
    })
}

export async function getRoomCategoriesHandler(req: Request, res: Response) {
    const hotelIdParam = req.query.hotelId;
    const hotelId = hotelIdParam !== undefined && hotelIdParam !== "" ? Number(hotelIdParam) : undefined;
    const response = await getRoomCategoriesService(hotelId);

    res.status(StatusCodes.OK).json({
        message: "Room categories found successfully",
        data: response,
        success: true,
    });
}

export async function getRoomCategoryByIdHandler(req: Request, res: Response) {
    const response = await getRoomCategoryByIdService(Number(req.params.id));

    res.status(StatusCodes.OK).json({
        message: "Room category found successfully",
        data: response,
        success: true,
    });
}