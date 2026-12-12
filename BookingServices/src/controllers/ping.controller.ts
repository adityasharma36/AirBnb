import { NextFunction, Request, Response } from "express";
import logger from "../config/logger.config";
import { addEmailToQueue } from "../producers/mail.producer";

export const pingHandler = async (req: Request, res: Response, next: NextFunction) => {


    addEmailToQueue({
        to:"adityasharma736630@gmail.com",
        subject:"Checking Mail",
        templateid:"welcome",
        params:{
            name:"marco-god",
            appName:"Booking Application"
        }
    })
    logger.info("Ping request received");
    res.status(200).json({ message: "Pong!" });

    
}

// 1. have some unique id generator

// 2. put the id in the current request 