import { Router } from "express";
import {
    startSchedulerHandler,
    stopSchedulerHandler,
    getSchedulerStatusHandler,
    manualExtendAvailabilityHandler
} from "../../controllers/roomScheduler.controller";

const roomSchedulerrouter = Router();

roomSchedulerrouter.post("/start", startSchedulerHandler);


roomSchedulerrouter.post("/stop", stopSchedulerHandler);


roomSchedulerrouter.get("/status", getSchedulerStatusHandler);


roomSchedulerrouter.post("/extend", manualExtendAvailabilityHandler);

export default roomSchedulerrouter; 