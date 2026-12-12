import { Job, Worker } from "bullmq";
import { NotificationDTO } from "../dtos/notification.dto";
import { MAILER_QUEUE } from "../queue/mailer.queue";
import { getRedisConnObj } from "../config/redis.config";
import { MAILER_PAYLOAD } from "../producers/email.producers";
import { renderMailTemplate } from "../templates/templates.handler";
import { sendMail } from "../services/nodemailer.service";
import logger from "../config/logger.config";

export const setupMailerWorker = () => {

    const emailProcessor = new Worker<NotificationDTO>(

        MAILER_QUEUE,
        async (job: Job<NotificationDTO>) => {

            logger.info(`Processing email job: ${job.id}`);

            if (job.name !== MAILER_PAYLOAD) {
                throw new Error("payload miss matched");
            }

            // call the services logic here

            const payload = job.data;

            logger.info(`Email payload received for ${payload.to}`);

            const emailContent = await renderMailTemplate(
                payload.templateid,
                payload.params
            );

            await sendMail(
                payload.to,
                payload.subject,
                emailContent
            );

            logger.info(`Mail sent to ${payload.to} with subject ${payload.subject}`);

            return {
                success: true,
                to: payload.to
            };
        },

        {
            connection: getRedisConnObj()
        }
    );

    emailProcessor.on("failed", (job, err) => {
        logger.error(`Email job ${job?.id} failed: ${err.message}`);
    });

    emailProcessor.on("completed", (job) => {
        logger.info(`Email job ${job.id} completed successfully`);
    });

    emailProcessor.on("error", (err) => {
        logger.error(`Email worker error: ${err.message}`);
    });

    return emailProcessor;
};