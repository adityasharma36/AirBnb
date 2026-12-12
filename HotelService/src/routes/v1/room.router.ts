

import express from 'express'
import { validateRequestBody } from '../../validator';
import { roomSchema } from '../../validator/room.validator';
import { createBulkRoomHandler } from '../../controllers/room.controller';

const roomRouter = express.Router();



roomRouter.post('/',validateRequestBody(roomSchema),createBulkRoomHandler);

export default roomRouter;