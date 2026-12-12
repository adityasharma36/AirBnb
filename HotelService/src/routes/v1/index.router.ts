import express from 'express';

import hotelRouter from './hotel.router';
import roomRouter from './room.router';
import roomSchedulerrouter from './roomScheduler.router';

const v1Router = express.Router();


v1Router.use('/hotels', hotelRouter);
v1Router.use('/rooms-generation',roomRouter);
v1Router.use('/scheduler', roomSchedulerrouter);
export default v1Router;