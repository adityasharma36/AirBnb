import { serverConfig } from "../config/serverConfig"
import { RoomGenerationJob } from "../dto/roomGeneration.dto";
import { jobQueue } from "../queue/job.queue"


export const addJobToQueue = async (payload:RoomGenerationJob) =>{
    await jobQueue.add(serverConfig.JOB_PAYLOAD,payload);
    console.log(`Data addded to Queue ${JSON.stringify(payload)}`)
}