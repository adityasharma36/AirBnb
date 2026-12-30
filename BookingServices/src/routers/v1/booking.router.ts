
import express from 'express';
import { validateRequestBody } from '../../validators';
import { bookingSchema } from '../../validators/booking.validator';
import {confirmBookingHandler, createBookingHandler, getUserBookingsHandler} from '../../controllers/booking.controller'

const bookingRouter = express.Router();

bookingRouter.post('/',validateRequestBody(bookingSchema),createBookingHandler);

bookingRouter.post('/confirm/:idempotencyKey',confirmBookingHandler);

bookingRouter.get('/user/:userId',getUserBookingsHandler);

export default bookingRouter;