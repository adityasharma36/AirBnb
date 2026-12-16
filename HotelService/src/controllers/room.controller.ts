import { Request, Response } from "express";

import { StatusCodes } from "http-status-codes";
import { addJobToQueue } from "../producer/job.producer";
import { getAvailbleRoomService, updateBookingIdToRoomService } from "../services/room.service";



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