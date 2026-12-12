import express from 'express'

import { serverConfig } from './config/serverConfig.ts';
import v1Router from './routes/v1/index.router.ts';
import { corelationMiddleware } from './middleware/corelation.middleware.ts';
import logger from './config/loggerConfig.ts';
import { genericError } from './middleware/generic.middleware.ts';
import { setupJobrWorker } from './processor/job.processor.ts';
import { startScheduler } from './scheduler/roomScheduler';

const app = express();

app.use(express.json());
app.use(corelationMiddleware)
app.use("/api/v1",v1Router)

app.use(genericError)

app.listen(serverConfig.PORT,()=>{

    console.log(`server has been running on port ${serverConfig.PORT} `)
    setupJobrWorker()
     startScheduler();
    logger.info('hello World this is me ')
})
