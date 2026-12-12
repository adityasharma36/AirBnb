
import { Queue } from "bullmq";
import { serverConfig } from "../config/serverConfig";
import { getRedisConfigObje } from "../config/redis";


export const jobQueue = new Queue(serverConfig.JOB_QUEUE,{
    connection:getRedisConfigObje()
})