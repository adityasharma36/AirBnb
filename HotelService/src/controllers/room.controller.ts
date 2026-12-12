import { Request, Response } from "express";

import { StatusCodes } from "http-status-codes";
import { addJobToQueue } from "../producer/job.producer";


export async function  createBulkRoomHandler(req:Request,res:Response){
    
   await addJobToQueue(req.body);

    res.status(StatusCodes.ACCEPTED).json({
        message:"Room Generation Job is Added",
        data : {},
        success : true
    })
}