

import express from 'express'
import { validateRequestBody } from '../../validator';
import {  roomAvailbleSchema, roomBookingUpdateSchema, roomSchema } from '../../validator/room.validator';
import { createBulkRoomHandler, getAvailableRoomHandler, updateRoomHandler } from '../../controllers/room.controller';

const roomRouter = express.Router();



roomRouter.post('/generation',validateRequestBody(roomSchema),createBulkRoomHandler);
roomRouter.get('/available',validateRequestBody(roomAvailbleSchema),getAvailableRoomHandler);
roomRouter.post('/update',validateRequestBody(roomBookingUpdateSchema),updateRoomHandler)

export default roomRouter;