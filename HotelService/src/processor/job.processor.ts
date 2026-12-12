import { Job, Worker } from "bullmq";
import { RoomGenerationJob } from "../dto/roomGeneration.dto";
import { serverConfig } from "../config/serverConfig";
import logger from "../config/loggerConfig";
import { getRedisConfigObje } from "../config/redis";
import { generateRoom } from "../services/roomGeneration.service";






export const setupJobrWorker = () => {

    const jobProcessor = new Worker<RoomGenerationJob>(

        serverConfig.JOB_QUEUE,
        async (job: Job<RoomGenerationJob>) => {

            logger.info(`Processing email job: ${job.id}`);

            if (job.name !== serverConfig.JOB_PAYLOAD) {
                throw new Error("payload miss matched");
            }

            // call the services logic here

            const payload = job.data;

           await generateRoom(payload);

           logger.info(`Room Generation is completed for :  ${JSON.stringify(payload)}`)


        },

        {
            connection: getRedisConfigObje()
        }
    );

    jobProcessor.on("failed", (job, err) => {
        logger.error(`Email job ${job?.id} failed: ${err.message}`);
    });

    jobProcessor.on("completed", (job) => {
        logger.info(`Email job ${job.id} completed successfully`);
    });

    jobProcessor.on("error", (err) => {
        logger.error(`Email worker error: ${err.message}`);
    });

    return jobProcessor;
};